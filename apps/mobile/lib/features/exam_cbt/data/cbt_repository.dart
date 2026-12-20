import '../../../core/network/api_client.dart';
import '../domain/cbt_models.dart';

class CBTRepository {
  const CBTRepository(this._api);
  final ApiClient _api;

  Future<List<CBTSchoolChoice>> listSchools() async {
    final response = await _api.get('/schools/');
    final schools = response['schools'] as List<dynamic>? ?? const [];
    return schools
        .map((item) => CBTSchoolChoice.fromJson(item as Map<String, dynamic>))
        .where((school) => school.isStudent)
        .toList(growable: false);
  }

  Future<ExamSession> startExam(
    String examId, {
    String token = '',
    String? schoolContext,
  }) async => ExamSession.fromJson(
    await _api.get(
      '/exams/$examId/start',
      query: schoolContext == null ? null : {'school_id': schoolContext},
      headers: token.isEmpty ? null : {'X-CBT-Token': token},
    ),
  );
  Future<AnswerSyncResult> syncAnswer(
    String userExamId,
    String questionId,
    String selectedOption,
  ) async => AnswerSyncResult.fromJson(
    await _api.post('/cbt/answers/sync', {
      'exam_id': userExamId,
      'question_id': questionId,
      'selected_option': selectedOption,
    }),
  );
  Future<SubmitResult> submitExam(String userExamId) async =>
      SubmitResult.fromJson(await _api.post('/exams/$userExamId/submit'));

  /// Melaporkan siswa keluar aplikasi/tab. Server memutuskan apakah layar
  /// harus dikunci dan hanya berlaku untuk mode CBT.
  Future<ScreenLockState> reportViolation(
    String userExamId,
    String event,
  ) async => ScreenLockState.fromJson(
    await _api.post('/cbt/violations', {
      'user_exam_id': userExamId,
      'event': event,
    }),
  );

  /// Polling status kunci supaya blokir yang dibuka guru langsung terasa.
  Future<ScreenLockState> screenLock(String userExamId) async =>
      ScreenLockState.fromJson(
        await _api.get('/exams/$userExamId/screen-lock'),
      );
}
