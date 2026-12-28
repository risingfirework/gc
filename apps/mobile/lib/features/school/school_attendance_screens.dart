import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/network/api_client.dart';
import '../common/async_ui.dart';
import 'school_admin_repository.dart';

const attendanceStatuses = <String, String>{
  'present': 'Hadir',
  'sick': 'Sakit',
  'permission': 'Izin',
  'absent': 'Alpa',
};

String _asString(dynamic value) => value?.toString() ?? '';
int _asInt(dynamic value) =>
    value is num ? value.toInt() : int.tryParse(_asString(value)) ?? 0;
bool _asBool(dynamic value) =>
    value == true || _asString(value).toLowerCase() == 'true';
List<dynamic> _asList(dynamic value) => value is List ? value : const [];

class AttendanceEntry {
  const AttendanceEntry({
    required this.id,
    required this.name,
    required this.email,
    required this.role,
    required this.status,
    required this.note,
  });

  final String id;
  final String name;
  final String email;
  final String role;
  final String status;
  final String note;

  factory AttendanceEntry.fromJson(Map<String, dynamic> json) =>
      AttendanceEntry(
        id: _asString(
          json['student_user_id'] ?? json['teacher_user_id'] ?? json['user_id'],
        ),
        name: _asString(json['name']),
        email: _asString(json['email']),
        role: _asString(json['role']),
        status: _asString(json['status']),
        note: _asString(json['note']),
      );

  Map<String, dynamic> toJson({required String idKey}) => {
    idKey: id,
    'status': status,
    'note': note,
  };
}

class AttendanceSheet {
  const AttendanceSheet({
    required this.classId,
    required this.date,
    required this.entries,
    required this.canRecord,
  });

  final String classId;
  final String date;
  final List<AttendanceEntry> entries;
  final bool canRecord;
}

class AttendanceSummaryRow {
  const AttendanceSummaryRow({
    required this.name,
    required this.present,
    required this.sick,
    required this.permission,
    required this.absent,
    required this.recorded,
  });

  final String name;
  final int present;
  final int sick;
  final int permission;
  final int absent;
  final int recorded;

  factory AttendanceSummaryRow.fromJson(Map<String, dynamic> json) =>
      AttendanceSummaryRow(
        name: _asString(json['name']),
        present: _asInt(json['present']),
        sick: _asInt(json['sick']),
        permission: _asInt(json['permission']),
        absent: _asInt(json['absent']),
        recorded: _asInt(json['recorded']),
      );
}

class SchoolAttendanceRepository {
  SchoolAttendanceRepository(this._api);
  final ApiClient _api;

  String _base(String schoolId) => '/schools/$schoolId';

  Future<AttendanceSheet> studentSheet(
    String schoolId,
    String classId,
    String date,
  ) async {
    final data = await _api.get(
      '${_base(schoolId)}/attendance',
      query: {'class_id': classId, 'date': date},
    );
    final sheet = data['sheet'] as Map<String, dynamic>? ?? const {};
    return AttendanceSheet(
      classId: _asString(sheet['class_id']),
      date: _asString(sheet['date']),
      entries: _asList(sheet['entries'])
          .whereType<Map<String, dynamic>>()
          .map(AttendanceEntry.fromJson)
          .toList(),
      canRecord: _asBool(data['can_record']),
    );
  }

  Future<int> saveStudentSheet(
    String schoolId, {
    required String classId,
    required String date,
    required List<AttendanceEntry> entries,
  }) async {
    final data = await _api.put('${_base(schoolId)}/attendance', {
      'class_id': classId,
      'date': date,
      'entries': [for (final e in entries) e.toJson(idKey: 'student_user_id')],
    });
    return _asInt(data['saved']);
  }

  Future<List<AttendanceSummaryRow>> studentSummary(
    String schoolId,
    String classId,
    String start,
    String end,
  ) async {
    final data = await _api.get(
      '${_base(schoolId)}/attendance/summary',
      query: {'class_id': classId, 'start': start, 'end': end},
    );
    return _asList(data['summary'])
        .whereType<Map<String, dynamic>>()
        .map(AttendanceSummaryRow.fromJson)
        .toList(growable: false);
  }

  Future<AttendanceSheet> teacherSheet(String schoolId, String date) async {
    final data = await _api.get(
      '${_base(schoolId)}/teacher-attendance',
      query: {'date': date},
    );
    final sheet = data['sheet'] as Map<String, dynamic>? ?? const {};
    return AttendanceSheet(
      classId: '',
      date: _asString(sheet['date']),
      entries: _asList(sheet['entries'])
          .whereType<Map<String, dynamic>>()
          .map(AttendanceEntry.fromJson)
          .toList(),
      canRecord: _asBool(data['can_record']),
    );
  }

  Future<int> saveTeacherSheet(
    String schoolId,
    String date,
    List<AttendanceEntry> entries,
  ) async {
    final data = await _api.put('${_base(schoolId)}/teacher-attendance', {
      'date': date,
      'entries': [for (final e in entries) e.toJson(idKey: 'teacher_user_id')],
    });
    return _asInt(data['saved']);
  }

  Future<List<AttendanceSummaryRow>> teacherSummary(
    String schoolId,
    String start,
    String end,
  ) async {
    final data = await _api.get(
      '${_base(schoolId)}/teacher-attendance/summary',
      query: {'start': start, 'end': end},
    );
    return _asList(data['summary'])
        .whereType<Map<String, dynamic>>()
        .map(AttendanceSummaryRow.fromJson)
        .toList(growable: false);
  }
}

final schoolAttendanceRepositoryProvider = Provider<SchoolAttendanceRepository>(
  (ref) => SchoolAttendanceRepository(ref.watch(apiClientProvider)),
);

/// Dialog pilih tanggal standar YYYY-MM-DD.
Future<String?> _askDate(BuildContext context, String initial) async {
  final parsed = DateTime.tryParse(initial);
  final picked = await showDatePicker(
    context: context,
    initialDate: parsed ?? DateTime.now(),
    firstDate: DateTime(2020),
    lastDate: DateTime(2100),
  );
  if (picked == null) return null;
  return picked.toIso8601String().substring(0, 10);
}

Widget _statusDropdown(
  AttendanceEntry entry,
  void Function(String status) onChanged,
) => SizedBox(
  width: 110,
  child: DropdownButtonFormField<String>(
    initialValue: attendanceStatuses.containsKey(entry.status)
        ? entry.status
        : 'present',
    isDense: true,
    decoration: const InputDecoration(labelText: 'Status'),
    items: [
      for (final entry in attendanceStatuses.entries)
        DropdownMenuItem(value: entry.key, child: Text(entry.value)),
    ],
    onChanged: (value) => value == null ? null : onChanged(value),
  ),
);

class _SummaryTable extends StatelessWidget {
  const _SummaryTable({required this.rows});
  final List<AttendanceSummaryRow> rows;

  @override
  Widget build(BuildContext context) => SingleChildScrollView(
    scrollDirection: Axis.horizontal,
    child: DataTable(
      columns: const [
        DataColumn(label: Text('Nama')),
        DataColumn(label: Text('H'), numeric: true),
        DataColumn(label: Text('S'), numeric: true),
        DataColumn(label: Text('I'), numeric: true),
        DataColumn(label: Text('A'), numeric: true),
        DataColumn(label: Text('Hari'), numeric: true),
      ],
      rows: [
        for (final row in rows)
          DataRow(
            cells: [
              DataCell(Text(row.name)),
              DataCell(Text('${row.present}')),
              DataCell(Text('${row.sick}')),
              DataCell(Text('${row.permission}')),
              DataCell(Text('${row.absent}')),
              DataCell(Text('${row.recorded}')),
            ],
          ),
      ],
    ),
  );
}

/// Absensi siswa: sheet harian per kelas + rekap rentang tanggal.
class StudentAttendanceScreen extends ConsumerStatefulWidget {
  const StudentAttendanceScreen({super.key, required this.schoolId});

  final String schoolId;

  @override
  ConsumerState<StudentAttendanceScreen> createState() =>
      _StudentAttendanceScreenState();
}

class _StudentAttendanceScreenState
    extends ConsumerState<StudentAttendanceScreen>
    with SingleTickerProviderStateMixin {
  late final TabController _tabs = TabController(length: 2, vsync: this);
  LoadState<List<SchoolClass>> _classes = const LoadState(loading: true);
  LoadState<AttendanceSheet> _sheet = const LoadState(loading: true);
  LoadState<List<AttendanceSummaryRow>> _summary = const LoadState();
  String _classId = '';
  String _date = DateTime.now().toIso8601String().substring(0, 10);
  String _start = DateTime.now()
      .subtract(const Duration(days: 30))
      .toIso8601String()
      .substring(0, 10);
  String _end = DateTime.now().toIso8601String().substring(0, 10);
  bool _saving = false;

  SchoolAttendanceRepository get _repo =>
      ref.read(schoolAttendanceRepositoryProvider);
  SchoolAdminRepository get _admin => ref.read(schoolAdminRepositoryProvider);

  @override
  void initState() {
    super.initState();
    _bootstrap();
  }

  @override
  void dispose() {
    _tabs.dispose();
    super.dispose();
  }

  Future<void> _bootstrap() async {
    setState(() {
      _classes = LoadState<List<SchoolClass>>.busy();
      _sheet = LoadState<AttendanceSheet>.busy();
    });
    try {
      final years = await _admin.academicYears(widget.schoolId);
      final yearId =
          (years.where((item) => item.isCurrent).firstOrNull ??
                  years.firstOrNull)
              ?.id ??
          '';
      final classes = await _admin.classes(
        widget.schoolId,
        academicYearId: yearId,
      );
      if (!mounted) return;
      setState(() => _classes = LoadState<List<SchoolClass>>.value(classes));
      if (_classId.isEmpty) {
        _classId = classes.firstOrNull?.id ?? '';
      }
      await _loadSheet();
    } catch (error) {
      if (!mounted) return;
      setState(
        () =>
            _classes = LoadState<List<SchoolClass>>.failure(apiMessage(error)),
      );
    }
  }

  Future<void> _loadSheet() async {
    if (_classId.isEmpty) {
      setState(
        () => _sheet = LoadState<AttendanceSheet>.failure('Belum ada kelas.'),
      );
      return;
    }
    setState(() => _sheet = LoadState<AttendanceSheet>.busy());
    try {
      final sheet = await _repo.studentSheet(widget.schoolId, _classId, _date);
      if (!mounted) return;
      setState(() => _sheet = LoadState<AttendanceSheet>.value(sheet));
    } catch (error) {
      if (!mounted) return;
      setState(
        () => _sheet = LoadState<AttendanceSheet>.failure(apiMessage(error)),
      );
    }
  }

  Future<void> _selectClass(String value) async {
    setState(() => _classId = value);
    await _loadSheet();
  }

  Future<void> _pickDate() async {
    final date = await _askDate(context, _date);
    if (date == null) return;
    setState(() => _date = date);
    await _loadSheet();
  }

  void _setStatus(int index, String status) {
    final sheet = _sheet.data!;
    final entries = [...sheet.entries];
    final entry = entries[index];
    entries[index] = AttendanceEntry(
      id: entry.id,
      name: entry.name,
      email: entry.email,
      role: entry.role,
      status: status,
      note: entry.note,
    );
    setState(
      () => _sheet = LoadState.value(
        AttendanceSheet(
          classId: sheet.classId,
          date: sheet.date,
          entries: entries,
          canRecord: sheet.canRecord,
        ),
      ),
    );
  }

  Future<void> _save() async {
    final sheet = _sheet.data;
    if (sheet == null) return;
    setState(() => _saving = true);
    try {
      final saved = await _repo.saveStudentSheet(
        widget.schoolId,
        classId: sheet.classId,
        date: sheet.date,
        entries: sheet.entries,
      );
      if (!mounted) return;
      notify(context, 'Absensi tersimpan ($saved siswa).');
      await _loadSheet();
    } catch (error) {
      if (mounted) notify(context, apiMessage(error));
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  Future<void> _loadSummary() async {
    if (_classId.isEmpty) {
      setState(
        () => _summary = LoadState.failure('Pilih kelas terlebih dahulu.'),
      );
      return;
    }
    setState(() => _summary = LoadState<List<AttendanceSummaryRow>>.busy());
    try {
      final rows = await _repo.studentSummary(
        widget.schoolId,
        _classId,
        _start,
        _end,
      );
      if (!mounted) return;
      setState(
        () => _summary = LoadState<List<AttendanceSummaryRow>>.value(rows),
      );
    } catch (error) {
      if (!mounted) return;
      setState(
        () => _summary = LoadState<List<AttendanceSummaryRow>>.failure(
          apiMessage(error),
        ),
      );
    }
  }

  Future<void> _pickRange(bool start) async {
    final date = await _askDate(context, start ? _start : _end);
    if (date == null) return;
    setState(() {
      if (start) {
        _start = date;
      } else {
        _end = date;
      }
    });
    await _loadSummary();
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(
      title: const Text('Absensi Siswa'),
      bottom: TabBar(
        controller: _tabs,
        tabs: const [
          Tab(text: 'Harian'),
          Tab(text: 'Rekap'),
        ],
      ),
    ),
    body: TabBarView(
      controller: _tabs,
      children: [
        RefreshIndicator(
          onRefresh: _loadSheet,
          child: Column(
            children: [
              Padding(
                padding: const EdgeInsets.fromLTRB(16, 12, 16, 0),
                child: Row(
                  children: [
                    Expanded(
                      child: _classes.data == null
                          ? const SizedBox(height: 56)
                          : DropdownButtonFormField<String>(
                              initialValue: _classId.isEmpty ? null : _classId,
                              isExpanded: true,
                              decoration: const InputDecoration(
                                labelText: 'Kelas',
                              ),
                              items: [
                                for (final item in _classes.data!)
                                  DropdownMenuItem(
                                    value: item.id,
                                    child: Text(
                                      item.name,
                                      overflow: TextOverflow.ellipsis,
                                    ),
                                  ),
                              ],
                              onChanged: (value) =>
                                  value == null ? null : _selectClass(value),
                            ),
                    ),
                    const SizedBox(width: 8),
                    OutlinedButton(onPressed: _pickDate, child: Text(_date)),
                  ],
                ),
              ),
              Expanded(
                child: AsyncBody<AttendanceSheet>(
                  state: _sheet,
                  retry: _loadSheet,
                  emptyLabel: 'Tidak ada siswa di kelas ini.',
                  builder: (sheet) => Column(
                    children: [
                      Expanded(
                        child: ListView.builder(
                          padding: const EdgeInsets.fromLTRB(16, 8, 16, 8),
                          itemCount: sheet.entries.length,
                          itemBuilder: (context, index) {
                            final entry = sheet.entries[index];
                            return Card(
                              margin: const EdgeInsets.only(bottom: 8),
                              child: ListTile(
                                title: Text(entry.name),
                                subtitle: Text(entry.email),
                                trailing: _statusDropdown(
                                  entry,
                                  (status) => _setStatus(index, status),
                                ),
                              ),
                            );
                          },
                        ),
                      ),
                      if (sheet.canRecord)
                        Padding(
                          padding: const EdgeInsets.all(16),
                          child: FilledButton(
                            onPressed: _saving ? null : _save,
                            child: Text(
                              _saving ? 'Menyimpan...' : 'Simpan absensi',
                            ),
                          ),
                        ),
                    ],
                  ),
                ),
              ),
            ],
          ),
        ),
        RefreshIndicator(
          onRefresh: _loadSummary,
          child: ListView(
            physics: const AlwaysScrollableScrollPhysics(),
            padding: const EdgeInsets.all(16),
            children: [
              Row(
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
              const SizedBox(height: 12),
              AsyncBody<List<AttendanceSummaryRow>>(
                state: _summary,
                retry: _loadSummary,
                emptyLabel: 'Belum ada rekap pada rentang ini.',
                builder: (rows) => _SummaryTable(rows: rows),
              ),
            ],
          ),
        ),
      ],
    ),
  );
}

/// Absensi guru: sheet harian + rekap rentang tanggal.
class TeacherAttendanceScreen extends ConsumerStatefulWidget {
  const TeacherAttendanceScreen({super.key, required this.schoolId});

  final String schoolId;

  @override
  ConsumerState<TeacherAttendanceScreen> createState() =>
      _TeacherAttendanceScreenState();
}

class _TeacherAttendanceScreenState
    extends ConsumerState<TeacherAttendanceScreen>
    with SingleTickerProviderStateMixin {
  late final TabController _tabs = TabController(length: 2, vsync: this);
  LoadState<AttendanceSheet> _sheet = const LoadState(loading: true);
  LoadState<List<AttendanceSummaryRow>> _summary = const LoadState();
  String _date = DateTime.now().toIso8601String().substring(0, 10);
  String _start = DateTime.now()
      .subtract(const Duration(days: 30))
      .toIso8601String()
      .substring(0, 10);
  String _end = DateTime.now().toIso8601String().substring(0, 10);
  bool _saving = false;

  SchoolAttendanceRepository get _repo =>
      ref.read(schoolAttendanceRepositoryProvider);

  @override
  void initState() {
    super.initState();
    _loadSheet();
  }

  @override
  void dispose() {
    _tabs.dispose();
    super.dispose();
  }

  Future<void> _loadSheet() async {
    setState(() => _sheet = LoadState<AttendanceSheet>.busy());
    try {
      final sheet = await _repo.teacherSheet(widget.schoolId, _date);
      if (!mounted) return;
      setState(() => _sheet = LoadState<AttendanceSheet>.value(sheet));
    } catch (error) {
      if (!mounted) return;
      setState(
        () => _sheet = LoadState<AttendanceSheet>.failure(apiMessage(error)),
      );
    }
  }

  Future<void> _pickDate() async {
    final date = await _askDate(context, _date);
    if (date == null) return;
    setState(() => _date = date);
    await _loadSheet();
  }

  void _setStatus(int index, String status) {
    final sheet = _sheet.data!;
    final entries = [...sheet.entries];
    final entry = entries[index];
    entries[index] = AttendanceEntry(
      id: entry.id,
      name: entry.name,
      email: entry.email,
      role: entry.role,
      status: status,
      note: entry.note,
    );
    setState(
      () => _sheet = LoadState.value(
        AttendanceSheet(
          classId: sheet.classId,
          date: sheet.date,
          entries: entries,
          canRecord: sheet.canRecord,
        ),
      ),
    );
  }

  Future<void> _save() async {
    final sheet = _sheet.data;
    if (sheet == null) return;
    setState(() => _saving = true);
    try {
      final saved = await _repo.saveTeacherSheet(
        widget.schoolId,
        sheet.date,
        sheet.entries,
      );
      if (!mounted) return;
      notify(context, 'Absensi guru tersimpan ($saved guru).');
      await _loadSheet();
    } catch (error) {
      if (mounted) notify(context, apiMessage(error));
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  Future<void> _loadSummary() async {
    setState(() => _summary = LoadState<List<AttendanceSummaryRow>>.busy());
    try {
      final rows = await _repo.teacherSummary(widget.schoolId, _start, _end);
      if (!mounted) return;
      setState(
        () => _summary = LoadState<List<AttendanceSummaryRow>>.value(rows),
      );
    } catch (error) {
      if (!mounted) return;
      setState(
        () => _summary = LoadState<List<AttendanceSummaryRow>>.failure(
          apiMessage(error),
        ),
      );
    }
  }

  Future<void> _pickRange(bool start) async {
    final date = await _askDate(context, start ? _start : _end);
    if (date == null) return;
    setState(() {
      if (start) {
        _start = date;
      } else {
        _end = date;
      }
    });
    await _loadSummary();
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(
      title: const Text('Absensi Guru'),
      bottom: TabBar(
        controller: _tabs,
        tabs: const [
          Tab(text: 'Harian'),
          Tab(text: 'Rekap'),
        ],
      ),
    ),
    body: TabBarView(
      controller: _tabs,
      children: [
        RefreshIndicator(
          onRefresh: _loadSheet,
          child: Column(
            children: [
              Padding(
                padding: const EdgeInsets.fromLTRB(16, 12, 16, 0),
                child: Align(
                  alignment: Alignment.centerLeft,
                  child: OutlinedButton(
                    onPressed: _pickDate,
                    child: Text(_date),
                  ),
                ),
              ),
              Expanded(
                child: AsyncBody<AttendanceSheet>(
                  state: _sheet,
                  retry: _loadSheet,
                  emptyLabel: 'Belum ada data guru.',
                  builder: (sheet) => Column(
                    children: [
                      Expanded(
                        child: ListView.builder(
                          padding: const EdgeInsets.fromLTRB(16, 8, 16, 8),
                          itemCount: sheet.entries.length,
                          itemBuilder: (context, index) {
                            final entry = sheet.entries[index];
                            return Card(
                              margin: const EdgeInsets.only(bottom: 8),
                              child: ListTile(
                                title: Text(entry.name),
                                subtitle: Text(
                                  '${entry.role} · ${entry.email}',
                                ),
                                trailing: _statusDropdown(
                                  entry,
                                  (status) => _setStatus(index, status),
                                ),
                              ),
                            );
                          },
                        ),
                      ),
                      if (sheet.canRecord)
                        Padding(
                          padding: const EdgeInsets.all(16),
                          child: FilledButton(
                            onPressed: _saving ? null : _save,
                            child: Text(
                              _saving ? 'Menyimpan...' : 'Simpan absensi',
                            ),
                          ),
                        ),
                    ],
                  ),
                ),
              ),
            ],
          ),
        ),
        RefreshIndicator(
          onRefresh: _loadSummary,
          child: ListView(
            physics: const AlwaysScrollableScrollPhysics(),
            padding: const EdgeInsets.all(16),
            children: [
              Row(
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
              const SizedBox(height: 12),
              AsyncBody<List<AttendanceSummaryRow>>(
                state: _summary,
                retry: _loadSummary,
                emptyLabel: 'Belum ada rekap pada rentang ini.',
                builder: (rows) => _SummaryTable(rows: rows),
              ),
            ],
          ),
        ),
      ],
    ),
  );
}
