import 'dart:async';
import 'package:connectivity_plus/connectivity_plus.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:shared_preferences/shared_preferences.dart';
import '../../../core/network/api_client.dart';
import '../data/cbt_repository.dart';
import '../domain/cbt_models.dart';

enum AnswerSaveStatus { idle, pending, saving, saved, offline, error }

/// Durasi layar kunci saat server tidak dapat dihubungi. Nilainya harus sama
/// dengan ScreenLockSeconds di backend.
const int defaultScreenLockSeconds = 5;

class CBTState {
  const CBTState({
    this.session,
    this.schools = const [],
    this.needsStartChoice = false,
    this.currentIndex = 0,
    this.answers = const {},
    this.doubtful = const {},
    this.remainingSeconds = 0,
    this.online = true,
    this.loading = true,
    this.submitting = false,
    this.saveStatus = AnswerSaveStatus.idle,
    this.error,
    this.result,
    this.securityEvents = const [],
    this.screenLocked = false,
    this.screenLockSecondsLeft = 0,
    this.screenLockViolationCount = 0,
  });
  final ExamSession? session;
  final List<CBTSchoolChoice> schools;
  final bool needsStartChoice;
  final int currentIndex;
  final Map<String, String> answers;
  final Set<String> doubtful;
  final int remainingSeconds;
  final bool online;
  final bool loading;
  final bool submitting;
  final AnswerSaveStatus saveStatus;
  final String? error;
  final SubmitResult? result;
  final List<String> securityEvents;

  /// True saat layar harus terkunci karena siswa keluar aplikasi/tab.
  final bool screenLocked;

  /// Sisa detik hitung mundur sebelum layar terbuka kembali.
  final int screenLockSecondsLeft;
  final int screenLockViolationCount;

  CBTState copyWith({
    ExamSession? session,
    List<CBTSchoolChoice>? schools,
    bool? needsStartChoice,
    int? currentIndex,
    Map<String, String>? answers,
    Set<String>? doubtful,
    int? remainingSeconds,
    bool? online,
    bool? loading,
    bool? submitting,
    AnswerSaveStatus? saveStatus,
    String? error,
    bool clearError = false,
    SubmitResult? result,
    List<String>? securityEvents,
    bool? screenLocked,
    int? screenLockSecondsLeft,
    int? screenLockViolationCount,
  }) => CBTState(
    session: session ?? this.session,
    schools: schools ?? this.schools,
    needsStartChoice: needsStartChoice ?? this.needsStartChoice,
    currentIndex: currentIndex ?? this.currentIndex,
    answers: answers ?? this.answers,
    doubtful: doubtful ?? this.doubtful,
    remainingSeconds: remainingSeconds ?? this.remainingSeconds,
    online: online ?? this.online,
    loading: loading ?? this.loading,
    submitting: submitting ?? this.submitting,
    saveStatus: saveStatus ?? this.saveStatus,
    error: clearError ? null : error ?? this.error,
    result: result ?? this.result,
    securityEvents: securityEvents ?? this.securityEvents,
    screenLocked: screenLocked ?? this.screenLocked,
    screenLockSecondsLeft: screenLockSecondsLeft ?? this.screenLockSecondsLeft,
    screenLockViolationCount:
        screenLockViolationCount ?? this.screenLockViolationCount,
  );

  /// Penguncian hanya berlaku bila sesi berjalan dan mode bank soal adalah CBT.
  /// Mode sell serta mode lain tetap bebas keluar aplikasi.
  bool get screenLockEligible {
    final session = this.session;
    return session != null && session.screenLockEnabled && session.isCBT;
  }
}

class CBTController extends StateNotifier<CBTState> {
  CBTController(this._examId, this._repository, this._connectivity)
    : super(const CBTState()) {
    _connectivitySubscription = _connectivity.onConnectivityChanged.listen(
      _connectivityChanged,
    );
    unawaited(initialize());
  }

  final String _examId;
  final CBTRepository _repository;
  final Connectivity _connectivity;
  final Map<String, String> _pending = {};
  final Map<String, Timer> _debounces = {};
  final Map<String, Future<bool>> _inFlight = {};
  late final StreamSubscription<List<ConnectivityResult>>
  _connectivitySubscription;
  Timer? _clock;
  Timer? _lockTicker;
  Timer? _lockPoll;
  Duration _serverOffset = Duration.zero;
  bool _submitStarted = false;
  bool _autoSubmitAttempted = false;

  Future<void> initialize() async {
    try {
      final connectivity = await _connectivity.checkConnectivity();
      final schools = await _repository.listSchools();
      state = state.copyWith(
        online: !connectivity.contains(ConnectivityResult.none),
        loading: false,
        needsStartChoice: true,
        schools: schools,
        clearError: true,
      );
    } on ApiFailure catch (error) {
      state = state.copyWith(
        loading: false,
        needsStartChoice: true,
        error: error.message,
      );
    } catch (_) {
      state = state.copyWith(
        loading: false,
        needsStartChoice: true,
        error: 'Pilihan sekolah gagal dimuat. Ujian mandiri tetap tersedia.',
      );
    }
  }

  Future<void> startExam({
    String token = '',
    String? schoolContext,
  }) async {
    state = state.copyWith(loading: true, clearError: true);
    try {
      final session = await _repository.startExam(
        _examId,
        token: token,
        schoolContext: schoolContext,
      );
      _serverOffset = session.serverTime.difference(DateTime.now().toUtc());
      final stored = await SharedPreferences.getInstance();
      final answers = <String, String>{};
      final doubtful = <String>{};
      for (final question in session.questions) {
        final answer = stored.getString(
          _answerKey(session.userExamId, question.id),
        );
        if (answer != null) answers[question.id] = answer;
        if (stored.getBool(_doubtKey(session.userExamId, question.id)) ?? false) {
          doubtful.add(question.id);
        }
      }
      state = state.copyWith(
        session: session,
        answers: answers,
        doubtful: doubtful,
        loading: false,
        needsStartChoice: false,
        clearError: true,
      );
      _updateClock();
      _clock = Timer.periodic(
        const Duration(milliseconds: 250),
        (_) => _updateClock(),
      );
    } on ApiFailure catch (error) {
      state = state.copyWith(loading: false, error: error.message);
    } catch (_) {
      state = state.copyWith(
        loading: false,
        error: 'Ujian tidak dapat dimuat.',
      );
    }
  }

  void selectAnswer(String questionId, String selectedOption) {
    final session = state.session;
    if (session == null ||
        state.result != null ||
        state.remainingSeconds <= 0) {
      return;
    }
    state = state.copyWith(
      answers: {...state.answers, questionId: selectedOption},
      saveStatus: state.online
          ? AnswerSaveStatus.pending
          : AnswerSaveStatus.offline,
      clearError: true,
    );
    _pending[questionId] = selectedOption;
    unawaited(_persistAnswer(session.userExamId, questionId, selectedOption));
    _debounces.remove(questionId)?.cancel();
    _debounces[questionId] = Timer(
      const Duration(milliseconds: 350),
      () => unawaited(_sync(questionId)),
    );
  }

  Future<bool> _sync(String questionId) {
    final existing = _inFlight[questionId];
    if (existing != null) return existing;
    final session = state.session;
    final option = _pending.remove(questionId);
    if (session == null || option == null) return Future.value(true);
    final operation = _performSync(session, questionId, option).whenComplete(
      () {
        _inFlight.remove(questionId);
        if (_pending.containsKey(questionId)) {
          _debounces[questionId] = Timer(
            Duration.zero,
            () => unawaited(_sync(questionId)),
          );
        }
      },
    );
    _inFlight[questionId] = operation;
    return operation;
  }

  Future<bool> _performSync(
    ExamSession session,
    String questionId,
    String option,
  ) async {
    if (!state.online) {
      _pending.putIfAbsent(questionId, () => option);
      return false;
    }
    state = state.copyWith(saveStatus: AnswerSaveStatus.saving);
    try {
      final result = await _repository.syncAnswer(
        session.userExamId,
        questionId,
        option,
      );
      if (!_pending.containsKey(questionId)) {
        state = state.copyWith(
          saveStatus: AnswerSaveStatus.saved,
          remainingSeconds: result.remainingSeconds,
          clearError: true,
        );
      }
      return true;
    } on ApiFailure catch (error) {
      _pending.putIfAbsent(questionId, () => option);
      state = state.copyWith(
        saveStatus: error.networkError
            ? AnswerSaveStatus.offline
            : AnswerSaveStatus.error,
        online: error.networkError ? false : state.online,
        error: error.networkError
            ? 'Jawaban ditahan di perangkat sampai koneksi kembali.'
            : error.message,
      );
      return false;
    }
  }

  Future<void> submit({bool automatic = false}) async {
    final session = state.session;
    if (session == null || _submitStarted) return;
    _submitStarted = true;
    state = state.copyWith(submitting: true, clearError: true);
    for (var timer in _debounces.values) {
      timer.cancel();
    }
    _debounces.clear();
    await Future.wait(_inFlight.values.toList());
    if (!state.online) {
      _submitStarted = false;
      state = state.copyWith(
        submitting: false,
        error:
            'Perangkat offline. Jawaban tetap tersimpan lokal; sambungkan internet untuk submit.',
      );
      return;
    }
    await Future.wait(_pending.keys.toList().map(_sync));
    if (_pending.isNotEmpty) {
      _submitStarted = false;
      state = state.copyWith(
        submitting: false,
        error: 'Sebagian jawaban belum tersinkron. Coba submit kembali.',
      );
      return;
    }
    try {
      final result = await _repository.submitExam(session.userExamId);
      await _clearStoredExam(session);
      state = state.copyWith(
        result: result,
        submitting: false,
        clearError: true,
      );
    } on ApiFailure catch (error) {
      _submitStarted = false;
      state = state.copyWith(
        submitting: false,
        error: automatic ? 'Waktu habis. ${error.message}' : error.message,
      );
    }
  }

  void previous() {
    if (state.currentIndex > 0) {
      state = state.copyWith(currentIndex: state.currentIndex - 1);
    }
  }

  void next() {
    final count = state.session?.questions.length ?? 0;
    if (state.currentIndex + 1 < count) {
      state = state.copyWith(currentIndex: state.currentIndex + 1);
    }
  }

  void goTo(int index) {
    if (index >= 0 && index < (state.session?.questions.length ?? 0)) {
      state = state.copyWith(currentIndex: index);
    }
  }

  void toggleDoubtful(String questionId) {
    final session = state.session;
    if (session == null) return;
    final next = {...state.doubtful};
    if (!next.remove(questionId)) next.add(questionId);
    state = state.copyWith(doubtful: next);
    unawaited(
      _persistDoubt(session.userExamId, questionId, next.contains(questionId)),
    );
  }

  void recordSecurityEvent(String event) {
    state = state.copyWith(
      securityEvents: [
        ...state.securityEvents.skip(
          state.securityEvents.length > 49
              ? state.securityEvents.length - 49
              : 0,
        ),
        event,
      ],
    );
    if (state.screenLockEligible) {
      unawaited(reportViolation(event));
    }
  }

  /// Melaporkan pelanggaran ke server lalu memunculkan layar kunci bila server
  /// memutuskan demikian. Untuk mode non-CBT server menjawab Enforced false
  /// sehingga layar tidak pernah terkunci.
  Future<void> reportViolation(String event) async {
    final session = state.session;
    if (session == null || state.result != null || _submitStarted) return;
    try {
      final lock = await _repository.reportViolation(session.userExamId, event);
      if (lock.enforced && lock.locked) {
        _applyLock(lock);
      }
    } catch (_) {
      // Jaringan gagal saat melaporkan: kunci lokal tetap dipasang agar siswa
      // tidak bisa melewati layar, lalu dibuka otomatis oleh ticker.
      if (state.screenLockEligible) {
        _applyLock(
          ScreenLockState(
            locked: true,
            enforced: true,
            lockSeconds: defaultScreenLockSeconds,
            serverTime: DateTime.now().toUtc(),
          ),
        );
      }
    }
  }

  void _applyLock(ScreenLockState lock) {
    final now = lock.serverTime ?? DateTime.now().toUtc().add(_serverOffset);
    final until = lock.unlockUntil;
    var seconds = lock.lockSeconds;
    if (until != null) {
      final remaining = until.difference(now).inMilliseconds;
      if (remaining > 0) {
        seconds = (remaining / 1000).ceil();
      } else {
        // Sudah lewat di server, tidak perlu mengunci.
        seconds = 0;
      }
    }
    if (seconds <= 0) {
      _clearLock();
      return;
    }
    state = state.copyWith(
      screenLocked: true,
      screenLockSecondsLeft: seconds,
      screenLockViolationCount: lock.violationCount,
    );
    _lockTicker?.cancel();
    _lockTicker = Timer.periodic(const Duration(seconds: 1), (_) {
      if (!state.screenLocked) return;
      final next = state.screenLockSecondsLeft - 1;
      if (next <= 0) {
        _clearLock();
      } else {
        state = state.copyWith(screenLockSecondsLeft: next);
      }
    });
    _startLockPolling();
  }

  void _clearLock() {
    _lockTicker?.cancel();
    _lockTicker = null;
    _lockPoll?.cancel();
    _lockPoll = null;
    if (state.screenLocked || state.screenLockSecondsLeft != 0) {
      state = state.copyWith(screenLocked: false, screenLockSecondsLeft: 0);
    }
  }

  /// Guru atau admin dapat membuka blokir lebih awal, jadi layar tetap
  /// ditanyakan ke server selama terkunci.
  void _startLockPolling() {
    if (_lockPoll != null) return;
    _lockPoll = Timer.periodic(const Duration(seconds: 2), (_) async {
      final session = state.session;
      if (session == null || !state.screenLocked) return;
      try {
        final lock = await _repository.screenLock(session.userExamId);
        if (lock.enforced && !lock.locked) {
          _clearLock();
        } else if (lock.enforced && lock.locked) {
          final now =
              lock.serverTime ?? DateTime.now().toUtc().add(_serverOffset);
          final until = lock.unlockUntil;
          if (until != null) {
            final remaining = until.difference(now).inMilliseconds;
            state = state.copyWith(
              screenLockSecondsLeft: remaining <= 0
                  ? 1
                  : (remaining / 1000).ceil(),
            );
          }
        }
      } catch (_) {
        // Offline saat polling: biarkan ticker lokal yang mengatur buka.
      }
    });
  }

  void _updateClock() {
    final session = state.session;
    if (session == null || state.result != null) return;
    final adjustedNow = DateTime.now().toUtc().add(_serverOffset);
    final milliseconds = session.endsAt.difference(adjustedNow).inMilliseconds;
    final seconds = milliseconds <= 0 ? 0 : (milliseconds / 1000).ceil();
    if (seconds != state.remainingSeconds) {
      state = state.copyWith(remainingSeconds: seconds);
    }
    if (seconds == 0 && !_submitStarted && !_autoSubmitAttempted) {
      _autoSubmitAttempted = true;
      unawaited(submit(automatic: true));
    }
  }

  void _connectivityChanged(List<ConnectivityResult> results) {
    final online = !results.contains(ConnectivityResult.none);
    state = state.copyWith(
      online: online,
      saveStatus: online ? state.saveStatus : AnswerSaveStatus.offline,
    );
    if (online) {
      for (final questionId in _pending.keys.toList()) {
        unawaited(_sync(questionId));
      }
      if (state.remainingSeconds == 0 && state.result == null) {
        _autoSubmitAttempted = false;
      }
    }
  }

  Future<void> _persistAnswer(
    String exam,
    String question,
    String answer,
  ) async => (await SharedPreferences.getInstance()).setString(
    _answerKey(exam, question),
    answer,
  );
  Future<void> _persistDoubt(String exam, String question, bool value) async =>
      (await SharedPreferences.getInstance()).setBool(
        _doubtKey(exam, question),
        value,
      );
  String _answerKey(String exam, String question) =>
      'cbt:$exam:answer:$question';
  String _doubtKey(String exam, String question) => 'cbt:$exam:doubt:$question';
  Future<void> _clearStoredExam(ExamSession session) async {
    final storage = await SharedPreferences.getInstance();
    for (final question in session.questions) {
      await storage.remove(_answerKey(session.userExamId, question.id));
      await storage.remove(_doubtKey(session.userExamId, question.id));
    }
  }

  @override
  void dispose() {
    _clock?.cancel();
    _lockTicker?.cancel();
    _lockPoll?.cancel();
    for (var timer in _debounces.values) {
      timer.cancel();
    }
    _connectivitySubscription.cancel();
    super.dispose();
  }
}

final cbtRepositoryProvider = Provider<CBTRepository>(
  (ref) => CBTRepository(ref.watch(apiClientProvider)),
);
final cbtControllerProvider = StateNotifierProvider.autoDispose
    .family<CBTController, CBTState, String>((ref, examId) {
      return CBTController(
        examId,
        ref.watch(cbtRepositoryProvider),
        Connectivity(),
      );
    });
