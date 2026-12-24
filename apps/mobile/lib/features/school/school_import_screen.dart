import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/network/api_client.dart';
import '../common/async_ui.dart';

class ImportIssueRow {
  const ImportIssueRow({
    required this.row,
    required this.field,
    required this.message,
    required this.level,
  });
  final int row;
  final String field;
  final String message;
  final String level;

  factory ImportIssueRow.fromJson(Map<String, dynamic> json) => ImportIssueRow(
    row: (json['row'] as num?)?.toInt() ?? 0,
    field: json['field']?.toString() ?? '',
    message: json['message']?.toString() ?? '',
    level: json['level']?.toString() ?? '',
  );
}

class ImportValidation {
  const ImportValidation({
    required this.total,
    required this.valid,
    required this.warnings,
    required this.rejected,
    required this.issues,
  });
  final int total;
  final int valid;
  final int warnings;
  final int rejected;
  final List<ImportIssueRow> issues;

  factory ImportValidation.fromJson(Map<String, dynamic> json) =>
      ImportValidation(
        total: (json['total'] as num?)?.toInt() ?? 0,
        valid: (json['valid'] as num?)?.toInt() ?? 0,
        warnings: (json['warnings'] as num?)?.toInt() ?? 0,
        rejected: (json['rejected'] as num?)?.toInt() ?? 0,
        issues: ((json['issues'] as List<dynamic>?) ?? const [])
            .map((e) => ImportIssueRow.fromJson(e as Map<String, dynamic>))
            .toList(growable: false),
      );

  bool get canCommit => rejected == 0;
}

class SchoolImportRepository {
  const SchoolImportRepository(this._api);
  final ApiClient _api;

  Future<ImportValidation> validateStudents(
    String schoolId,
    List<Map<String, dynamic>> records,
  ) async {
    final data = await _api.post(
      '/schools/$schoolId/imports/students/validate',
      {'records': records},
    );
    return ImportValidation.fromJson(
      data['validation'] as Map<String, dynamic>,
    );
  }

  Future<ImportValidation> validateTeachers(
    String schoolId,
    List<Map<String, dynamic>> records,
  ) async {
    final data = await _api.post(
      '/schools/$schoolId/imports/teachers/validate',
      {'records': records},
    );
    return ImportValidation.fromJson(
      data['validation'] as Map<String, dynamic>,
    );
  }

  Future<Map<String, dynamic>> commitStudents(
    String schoolId, {
    required String schoolLevel,
    required List<Map<String, dynamic>> records,
    required ImportValidation validation,
  }) => _api.post('/schools/$schoolId/imports/students/commit', {
    'school_level': schoolLevel,
    'records': records,
    'validation': {
      'total': validation.total,
      'valid': validation.valid,
      'warnings': validation.warnings,
      'rejected': validation.rejected,
      'issues': validation.issues
          .map(
            (e) => {
              'row': e.row,
              'field': e.field,
              'code': e.field,
              'message': e.message,
              'level': e.level,
            },
          )
          .toList(),
    },
  });

  Future<Map<String, dynamic>> commitTeachers(
    String schoolId, {
    required String schoolLevel,
    required List<Map<String, dynamic>> records,
    required ImportValidation validation,
  }) => _api.post('/schools/$schoolId/imports/teachers/commit', {
    'school_level': schoolLevel,
    'records': records,
    'validation': {
      'total': validation.total,
      'valid': validation.valid,
      'warnings': validation.warnings,
      'rejected': validation.rejected,
      'issues': validation.issues
          .map(
            (e) => {
              'row': e.row,
              'field': e.field,
              'code': e.field,
              'message': e.message,
              'level': e.level,
            },
          )
          .toList(),
    },
  });
}

final schoolImportRepositoryProvider = Provider<SchoolImportRepository>(
  (ref) => SchoolImportRepository(ref.watch(apiClientProvider)),
);

/// Parse CSV siswa: nama,nisn,nipd,nik,tanggal_lahir,gender.
List<Map<String, dynamic>> parseStudentCsv(String text) {
  final records = <Map<String, dynamic>>[];
  final lines = const LineSplitter().convert(text);
  var row = 0;
  for (final raw in lines) {
    final line = raw.trim();
    if (line.isEmpty) continue;
    final lower = line.toLowerCase();
    if (row == 0 && (lower.startsWith('nama') || lower.contains('nisn'))) {
      continue; // skip header
    }
    row++;
    final cells = line.split(',').map((c) => c.trim()).toList();
    records.add({
      'row': records.length + 1,
      'name': cells.isNotEmpty ? cells[0] : '',
      'nisn': cells.length > 1 ? cells[1] : '',
      'nipd': cells.length > 2 ? cells[2] : '',
      'nik': cells.length > 3 ? cells[3] : '',
      'birth_date': cells.length > 4 ? cells[4] : '',
      'gender': cells.length > 5 ? cells[5] : '',
    });
  }
  return records;
}

/// Parse CSV guru: nama,email,telepon,nip,nuptk.
List<Map<String, dynamic>> parseTeacherCsv(String text) {
  final records = <Map<String, dynamic>>[];
  final lines = const LineSplitter().convert(text);
  var first = true;
  for (final raw in lines) {
    final line = raw.trim();
    if (line.isEmpty) continue;
    final lower = line.toLowerCase();
    if (first && (lower.startsWith('nama') || lower.contains('email'))) {
      first = false;
      continue;
    }
    first = false;
    final cells = line.split(',').map((c) => c.trim()).toList();
    records.add({
      'row': records.length + 1,
      'name': cells.isNotEmpty ? cells[0] : '',
      'email': cells.length > 1 ? cells[1] : '',
      'phone': cells.length > 2 ? cells[2] : '',
      'nip': cells.length > 3 ? cells[3] : '',
      'nuptk': cells.length > 4 ? cells[4] : '',
    });
  }
  return records;
}

class SchoolImportScreen extends ConsumerStatefulWidget {
  const SchoolImportScreen({
    super.key,
    required this.schoolId,
    this.repository,
  });

  final String schoolId;
  final SchoolImportRepository? repository;

  @override
  ConsumerState<SchoolImportScreen> createState() => _SchoolImportScreenState();
}

class _SchoolImportScreenState extends ConsumerState<SchoolImportScreen> {
  bool _students = true;
  final _controller = TextEditingController();
  ImportValidation? _validation;
  List<Map<String, dynamic>> _records = const [];
  bool _busy = false;
  String? _error;
  String? _done;
  String _schoolLevel = '';

  SchoolImportRepository get _repo =>
      widget.repository ?? ref.read(schoolImportRepositoryProvider);

  @override
  void initState() {
    super.initState();
    _loadLevel();
  }

  Future<void> _loadLevel() async {
    try {
      final me =
          (await ref.read(apiClientProvider).get('/auth/me'))['user']
              as Map<String, dynamic>;
      if (mounted) {
        setState(() => _schoolLevel = me['school_level']?.toString() ?? '');
      }
    } on Object {
      // Level kosong: backend menolak saat commit dengan pesan jelas.
    }
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  Future<void> _validate() async {
    setState(() {
      _busy = true;
      _error = null;
      _done = null;
      _validation = null;
    });
    final records = _students
        ? parseStudentCsv(_controller.text)
        : parseTeacherCsv(_controller.text);
    if (records.isEmpty) {
      setState(() {
        _busy = false;
        _error = 'Tempel data CSV terlebih dahulu.';
      });
      return;
    }
    try {
      final validation = _students
          ? await _repo.validateStudents(widget.schoolId, records)
          : await _repo.validateTeachers(widget.schoolId, records);
      if (!mounted) return;
      setState(() {
        _records = records;
        _validation = validation;
        _busy = false;
      });
    } on Object {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _commit() async {
    final validation = _validation;
    if (validation == null) return;
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final result = _students
          ? await _repo.commitStudents(
              widget.schoolId,
              schoolLevel: _schoolLevel,
              records: _records,
              validation: validation,
            )
          : await _repo.commitTeachers(
              widget.schoolId,
              schoolLevel: _schoolLevel,
              records: _records,
              validation: validation,
            );
      if (!mounted) return;
      final imported = (result['imported'] as num?)?.toInt() ?? 0;
      final skipped = (result['skipped'] as num?)?.toInt() ?? 0;
      setState(() {
        _busy = false;
        _done = 'Impor selesai: $imported ditambahkan, $skipped dilewati.';
        _validation = null;
      });
    } on Object catch (error) {
      if (mounted) {
        setState(() {
          _busy = false;
          _error = apiMessage(error);
        });
      }
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Impor Data Sekolah')),
    body: ListView(
      padding: const EdgeInsets.all(16),
      children: [
        SegmentedButton<bool>(
          segments: const [
            ButtonSegment(value: true, label: Text('Siswa')),
            ButtonSegment(value: false, label: Text('Guru')),
          ],
          selected: {_students},
          onSelectionChanged: (value) => setState(() {
            _students = value.first;
            _validation = null;
            _done = null;
            _error = null;
          }),
        ),
        const SizedBox(height: 12),
        Text(
          _students
              ? 'Format: nama,nisn,nipd,nik,tanggal_lahir,gender\nNISN 10 digit; gender L/P; tanggal YYYY-MM-DD.'
              : 'Format: nama,email,telepon,nip,nuptk\nNIP minimal 8 digit; email unik.',
          style: Theme.of(context).textTheme.bodySmall,
        ),
        const SizedBox(height: 8),
        TextField(
          controller: _controller,
          minLines: 6,
          maxLines: 12,
          decoration: const InputDecoration(
            labelText: 'Data CSV',
            hintText: 'Andi,0011223344,,,,2010-05-01,L',
            border: OutlineInputBorder(),
          ),
        ),
        if (_error != null)
          Padding(
            padding: const EdgeInsets.only(top: 8),
            child: Text(
              _error!,
              style: const TextStyle(color: Colors.redAccent),
            ),
          ),
        const SizedBox(height: 12),
        FilledButton.icon(
          onPressed: _busy ? null : _validate,
          icon: const Icon(Icons.fact_check_outlined),
          label: Text(_busy ? 'Memproses...' : 'Periksa data'),
        ),
        if (_validation != null) ...[
          const SizedBox(height: 16),
          Card(
            child: Padding(
              padding: const EdgeInsets.all(12),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    'Total ${_validation!.total} · Valid ${_validation!.valid}'
                    ' · Peringatan ${_validation!.warnings}'
                    ' · Ditolak ${_validation!.rejected}',
                  ),
                  for (final issue in _validation!.issues)
                    Padding(
                      padding: const EdgeInsets.only(top: 4),
                      child: Text(
                        'Baris ${issue.row}: ${issue.message}',
                        style: TextStyle(
                          color: issue.level == 'error'
                              ? Colors.redAccent
                              : Colors.orangeAccent,
                          fontSize: 12,
                        ),
                      ),
                    ),
                ],
              ),
            ),
          ),
          const SizedBox(height: 12),
          FilledButton(
            onPressed: _busy || !_validation!.canCommit ? null : _commit,
            child: const Text('Komfirmasi impor'),
          ),
          if (!_validation!.canCommit)
            const Padding(
              padding: EdgeInsets.only(top: 8),
              child: Text('Perbaiki baris berlabel error sebelum melanjutkan.'),
            ),
        ],
        if (_done != null)
          Padding(padding: const EdgeInsets.only(top: 16), child: Text(_done!)),
      ],
    ),
  );
}
