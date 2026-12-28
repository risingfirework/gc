import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/network/api_client.dart';
import '../common/async_ui.dart';
import '../school/school_admin_screens.dart'
    show InlineFormSheet, FormFieldSpec;

String _asString(dynamic value) => value?.toString() ?? '';
int _asInt(dynamic value) =>
    value is num ? value.toInt() : int.tryParse(_asString(value)) ?? 0;
List<dynamic> _asList(dynamic value) => value is List ? value : const [];

/// Kelas & mapel yang diajar guru (untuk dropdown jurnal).
class JournalAssignment {
  const JournalAssignment({
    required this.classId,
    required this.className,
    required this.schoolId,
    required this.schoolName,
    required this.subjectId,
    required this.subjectName,
  });

  final String classId;
  final String className;
  final String schoolId;
  final String schoolName;
  final String subjectId;
  final String subjectName;

  factory JournalAssignment.fromJson(Map<String, dynamic> json) =>
      JournalAssignment(
        classId: _asString(json['class_id']),
        className: _asString(json['class_name']),
        schoolId: _asString(json['school_id']),
        schoolName: _asString(json['school_name']),
        subjectId: _asString(json['subject_id']),
        subjectName: _asString(json['subject_name']),
      );
}

class TeachingJournal {
  const TeachingJournal({
    required this.id,
    required this.classId,
    required this.className,
    required this.subjectId,
    required this.subjectName,
    required this.lessonDate,
    required this.periodStart,
    required this.periodCount,
    required this.material,
    required this.activity,
    required this.note,
    required this.absentStudents,
  });

  final String id;
  final String classId;
  final String className;
  final String subjectId;
  final String subjectName;
  final String lessonDate;
  final int periodStart;
  final int periodCount;
  final String material;
  final String activity;
  final String note;
  final String absentStudents;

  factory TeachingJournal.fromJson(Map<String, dynamic> json) =>
      TeachingJournal(
        id: _asString(json['id']),
        classId: _asString(json['class_id']),
        className: _asString(json['class_name']),
        subjectId: _asString(json['subject_id']),
        subjectName: _asString(json['subject_name']),
        lessonDate: _asString(json['lesson_date']),
        periodStart: _asInt(json['period_start']),
        periodCount: _asInt(json['period_count']),
        material: _asString(json['material']),
        activity: _asString(json['activity']),
        note: _asString(json['note']),
        absentStudents: _asString(json['absent_students']),
      );
}

class ScheduleSlot {
  const ScheduleSlot({
    required this.id,
    required this.classId,
    required this.className,
    required this.subjectId,
    required this.subjectName,
    required this.teacherUserId,
    required this.teacherName,
    required this.dayOfWeek,
    required this.periodStart,
    required this.periodCount,
    required this.room,
    required this.note,
  });

  final String id;
  final String classId;
  final String className;
  final String subjectId;
  final String subjectName;
  final String teacherUserId;
  final String teacherName;
  final int dayOfWeek;
  final int periodStart;
  final int periodCount;
  final String room;
  final String note;

  factory ScheduleSlot.fromJson(Map<String, dynamic> json) => ScheduleSlot(
    id: _asString(json['id']),
    classId: _asString(json['class_id']),
    className: _asString(json['class_name']),
    subjectId: _asString(json['subject_id']),
    subjectName: _asString(json['subject_name']),
    teacherUserId: _asString(json['teacher_user_id']),
    teacherName: _asString(json['teacher_name']),
    dayOfWeek: _asInt(json['day_of_week']),
    periodStart: _asInt(json['period_start']),
    periodCount: _asInt(json['period_count']),
    room: _asString(json['room']),
    note: _asString(json['note']),
  );
}

const dayLabels = <int, String>{
  1: 'Senin',
  2: 'Selasa',
  3: 'Rabu',
  4: 'Kamis',
  5: 'Jumat',
  6: 'Sabtu',
};

String dayLabel(int day) => dayLabels[day] ?? 'Hari $day';

class TeacherJournalRepository {
  TeacherJournalRepository(this._api);
  final ApiClient _api;

  Future<List<JournalAssignment>> assignments() async {
    final data = await _api.get('/teacher/journal-assignments');
    return _asList(data['assignments'])
        .whereType<Map<String, dynamic>>()
        .map(JournalAssignment.fromJson)
        .toList(growable: false);
  }

  Future<List<TeachingJournal>> journals(String start, String end) async {
    final data = await _api.get(
      '/teacher/journals',
      query: {'start': start, 'end': end},
    );
    return _asList(data['journals'])
        .whereType<Map<String, dynamic>>()
        .map(TeachingJournal.fromJson)
        .toList(growable: false);
  }

  Future<void> createJournal(Map<String, dynamic> body) =>
      _api.post('/teacher/journals', body);

  Future<void> updateJournal(String id, Map<String, dynamic> body) =>
      _api.patch('/teacher/journals/$id', body);

  Future<void> deleteJournal(String id) => _api.delete('/teacher/journals/$id');

  Future<List<ScheduleSlot>> mySchedule() async {
    final data = await _api.get('/teacher/schedule');
    return _asList(data['slots'])
        .whereType<Map<String, dynamic>>()
        .map(ScheduleSlot.fromJson)
        .toList(growable: false);
  }
}

final teacherJournalRepositoryProvider = Provider<TeacherJournalRepository>(
  (ref) => TeacherJournalRepository(ref.watch(apiClientProvider)),
);

/// Jurnal mengajar guru: daftar + tambah/edit/hapus.
class TeachingJournalScreen extends ConsumerStatefulWidget {
  const TeachingJournalScreen({super.key});

  @override
  ConsumerState<TeachingJournalScreen> createState() =>
      _TeachingJournalScreenState();
}

class _TeachingJournalScreenState extends ConsumerState<TeachingJournalScreen> {
  LoadState<List<TeachingJournal>> _journals = const LoadState(loading: true);
  List<JournalAssignment> _assignments = const [];
  String _start = DateTime.now()
      .subtract(const Duration(days: 30))
      .toIso8601String()
      .substring(0, 10);
  String _end = DateTime.now().toIso8601String().substring(0, 10);

  TeacherJournalRepository get _repo =>
      ref.read(teacherJournalRepositoryProvider);

  @override
  void initState() {
    super.initState();
    _bootstrap();
  }

  Future<void> _bootstrap() async {
    setState(() => _journals = LoadState<List<TeachingJournal>>.busy());
    try {
      _assignments = await _repo.assignments();
    } on Object {
      // Assignment bersifat opsional; form tetap bisa diisi manual bila gagal.
    }
    try {
      final items = await _repo.journals(_start, _end);
      if (!mounted) return;
      setState(() => _journals = LoadState<List<TeachingJournal>>.value(items));
    } catch (error) {
      if (!mounted) return;
      setState(
        () => _journals = LoadState<List<TeachingJournal>>.failure(
          apiMessage(error),
        ),
      );
    }
  }

  Future<void> _pickRange(bool start) async {
    final initial = DateTime.tryParse(start ? _start : _end);
    final picked = await showDatePicker(
      context: context,
      initialDate: initial ?? DateTime.now(),
      firstDate: DateTime(2020),
      lastDate: DateTime(2100),
    );
    if (picked == null) return;
    setState(() {
      if (start) {
        _start = picked.toIso8601String().substring(0, 10);
      } else {
        _end = picked.toIso8601String().substring(0, 10);
      }
    });
    await _bootstrap();
  }

  Map<String, String> _classSubjectOf(TeachingJournal journal) {
    for (final item in _assignments) {
      if (item.classId == journal.classId &&
          item.subjectId == journal.subjectId) {
        return {'class': item.classId, 'subject': item.subjectId};
      }
    }
    return {'class': journal.classId, 'subject': journal.subjectId};
  }

  Future<void> _edit([TeachingJournal? journal]) async {
    final classOptions = <(String, String)>{};
    final subjectOptions = <(String, String)>{};
    for (final item in _assignments) {
      if (item.classId.isNotEmpty) {
        classOptions.add((item.classId, item.className));
      }
      if (item.subjectId.isNotEmpty) {
        subjectOptions.add((item.subjectId, item.subjectName));
      }
    }
    final selected = journal != null
        ? _classSubjectOf(journal)
        : _assignments.isEmpty
        ? const <String, String>{}
        : {
            'class': _assignments.first.classId,
            'subject': _assignments.first.subjectId,
          };
    final saved = await openFormSheet(
      context,
      builder: (sheetContext) => InlineFormSheet(
        title: journal == null ? 'Jurnal baru' : 'Sunting jurnal',
        note: 'Tanggal pakai format YYYY-MM-DD.',
        fields: [
          if (classOptions.isEmpty)
            FormFieldSpec.text(
              key: 'class',
              label: 'ID kelas',
              initial: selected['class'] ?? '',
            )
          else
            FormFieldSpec.dropdown(
              key: 'class',
              label: 'Kelas',
              options: classOptions.toList(growable: false),
              initial: selected['class'],
            ),
          if (subjectOptions.isEmpty)
            FormFieldSpec.text(
              key: 'subject',
              label: 'ID mapel',
              initial: selected['subject'] ?? '',
            )
          else
            FormFieldSpec.dropdown(
              key: 'subject',
              label: 'Mapel',
              options: subjectOptions.toList(growable: false),
              initial: selected['subject'],
            ),
          FormFieldSpec.text(
            key: 'date',
            label: 'Tanggal (YYYY-MM-DD)',
            initial: journal?.lessonDate ?? _end,
          ),
          FormFieldSpec.text(
            key: 'period_start',
            label: 'Jam ke-',
            keyboard: TextInputType.number,
            initial: journal == null ? '1' : '${journal.periodStart}',
          ),
          FormFieldSpec.text(
            key: 'period_count',
            label: 'Jumlah JP',
            keyboard: TextInputType.number,
            initial: journal == null ? '2' : '${journal.periodCount}',
          ),
          FormFieldSpec.text(
            key: 'material',
            label: 'Materi',
            initial: journal?.material ?? '',
          ),
          FormFieldSpec.text(
            key: 'activity',
            label: 'Kegiatan',
            initial: journal?.activity ?? '',
          ),
          FormFieldSpec.text(
            key: 'note',
            label: 'Catatan',
            initial: journal?.note ?? '',
          ),
        ],
        submitLabel: 'Simpan',
        onSubmit: (values) async {
          final body = {
            'class_id': values['class'] ?? '',
            'subject_id': values['subject'] ?? '',
            'lesson_date': values['date'] ?? '',
            'period_start': int.tryParse(values['period_start'] ?? '') ?? 1,
            'period_count': int.tryParse(values['period_count'] ?? '') ?? 1,
            'material': values['material'] ?? '',
            'activity': values['activity'] ?? '',
            'note': values['note'] ?? '',
          };
          if (journal == null) {
            await _repo.createJournal(body);
          } else {
            await _repo.updateJournal(journal.id, body);
          }
        },
      ),
    );
    if (saved == true) await _bootstrap();
  }

  Future<void> _delete(TeachingJournal journal) async {
    if (!await confirmDialog(
      context,
      'Hapus jurnal ${journal.lessonDate} (${journal.className})?',
    )) {
      return;
    }
    try {
      await _repo.deleteJournal(journal.id);
      if (!mounted) return;
      notify(context, 'Jurnal dihapus.');
      await _bootstrap();
    } catch (error) {
      if (mounted) notify(context, apiMessage(error));
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Jurnal Mengajar')),
    floatingActionButton: FloatingActionButton.extended(
      onPressed: () => _edit(),
      icon: const Icon(Icons.add),
      label: const Text('Jurnal baru'),
    ),
    body: RefreshIndicator(
      onRefresh: _bootstrap,
      child: Column(
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(16, 12, 16, 0),
            child: Row(
              children: [
                Expanded(
                  child: OutlinedButton(
                    onPressed: () => _pickRange(true),
                    child: Text('Mulai: $_start'),
                  ),
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: OutlinedButton(
                    onPressed: () => _pickRange(false),
                    child: Text('Akhir: $_end'),
                  ),
                ),
              ],
            ),
          ),
          Expanded(
            child: AsyncBody<List<TeachingJournal>>(
              state: _journals,
              retry: _bootstrap,
              emptyLabel: 'Belum ada jurnal pada rentang ini.',
              builder: (items) => ListView.builder(
                padding: const EdgeInsets.fromLTRB(16, 12, 16, 88),
                itemCount: items.length,
                itemBuilder: (context, index) {
                  final item = items[index];
                  return Card(
                    margin: const EdgeInsets.only(bottom: 8),
                    child: ListTile(
                      title: Text('${item.className} · ${item.subjectName}'),
                      subtitle: Text(
                        '${item.lessonDate} · jam ke-${item.periodStart} '
                        '(${item.periodCount} JP)\n${item.material}',
                      ),
                      isThreeLine: true,
                      trailing: PopupMenuButton<String>(
                        onSelected: (value) =>
                            value == 'edit' ? _edit(item) : _delete(item),
                        itemBuilder: (context) => const [
                          PopupMenuItem(value: 'edit', child: Text('Sunting')),
                          PopupMenuItem(value: 'delete', child: Text('Hapus')),
                        ],
                      ),
                    ),
                  );
                },
              ),
            ),
          ),
        ],
      ),
    ),
  );
}

/// Jadwal mengajar guru: slot milik sendiri, dikelompokkan per hari.
class TeacherScheduleScreen extends ConsumerStatefulWidget {
  const TeacherScheduleScreen({super.key});

  @override
  ConsumerState<TeacherScheduleScreen> createState() =>
      _TeacherScheduleScreenState();
}

class _TeacherScheduleScreenState extends ConsumerState<TeacherScheduleScreen> {
  LoadState<List<ScheduleSlot>> _state = const LoadState(loading: true);

  TeacherJournalRepository get _repo =>
      ref.read(teacherJournalRepositoryProvider);

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() => _state = LoadState<List<ScheduleSlot>>.busy());
    try {
      final slots = await _repo.mySchedule();
      if (!mounted) return;
      setState(() => _state = LoadState<List<ScheduleSlot>>.value(slots));
    } catch (error) {
      if (!mounted) return;
      setState(
        () => _state = LoadState<List<ScheduleSlot>>.failure(apiMessage(error)),
      );
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Jadwal Mengajar')),
    body: RefreshIndicator(
      onRefresh: _load,
      child: AsyncBody<List<ScheduleSlot>>(
        state: _state,
        retry: _load,
        emptyLabel: 'Belum ada jadwal mengajar.',
        builder: (slots) {
          final byDay = <int, List<ScheduleSlot>>{};
          for (final slot in slots) {
            byDay.putIfAbsent(slot.dayOfWeek, () => []).add(slot);
          }
          final days = byDay.keys.toList()..sort();
          return ListView(
            physics: const AlwaysScrollableScrollPhysics(),
            padding: const EdgeInsets.all(16),
            children: [
              for (final day in days) ...[
                Text(
                  dayLabel(day),
                  style: Theme.of(context).textTheme.titleMedium,
                ),
                const SizedBox(height: 4),
                for (final slot
                    in (byDay[day]!
                      ..sort((a, b) => a.periodStart.compareTo(b.periodStart))))
                  Card(
                    margin: const EdgeInsets.only(bottom: 8),
                    child: ListTile(
                      title: Text('${slot.subjectName} · ${slot.className}'),
                      subtitle: Text(
                        'Jam ke-${slot.periodStart} (${slot.periodCount} JP)'
                        '${slot.room.isEmpty ? '' : ' · Ruang ${slot.room}'}',
                      ),
                    ),
                  ),
                const SizedBox(height: 8),
              ],
            ],
          );
        },
      ),
    ),
  );
}
