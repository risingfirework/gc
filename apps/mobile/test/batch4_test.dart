import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:tka_mobile/core/network/api_client.dart';
import 'package:tka_mobile/features/eraport/eraport_repository.dart';
import 'package:tka_mobile/features/eraport/eraport_screens.dart';
import 'package:tka_mobile/features/school/school_import_screen.dart';

class FakeERaportApi extends ApiClient {
  FakeERaportApi();

  final List<Map<String, dynamic>> createdPeriods = [];
  final List<Map<String, dynamic>> graded = [];
  final List<Map<String, dynamic>> approved = [];
  final List<Map<String, dynamic>> committedStudents = [];
  final List<Map<String, dynamic>> validatedStudents = [];

  @override
  Future<Map<String, dynamic>> get(
    String path, {
    Map<String, dynamic>? query,
    Map<String, dynamic>? headers,
  }) async {
    if (path == '/schools/s-1/report-periods') {
      return {
        'periods': [
          {
            'id': 'per-1',
            'name': 'Ganjil 2026/2027',
            'semester': 'ganjil',
            'status': 'active',
            'academic_year_id': 'y-1',
            'starts_on': '2026-07-01',
            'ends_on': '2026-12-20',
          },
        ],
      };
    }
    if (path == '/schools/s-1/report-cards') {
      return {
        'report_cards': [
          {
            'id': 'card-1',
            'student_name': 'Andi',
            'class_name': 'X-A',
            'status': 'draft',
            'period_name': 'Ganjil 2026/2027',
            'semester': 'ganjil',
            'nisn': '0011223344',
            'editable_subjects': [
              {'id': 'sub-1', 'name': 'Matematika'},
            ],
            'can_approve_teacher': true,
            'can_approve_principal': false,
            'can_issue_document': false,
          },
        ],
      };
    }
    if (path == '/schools/s-1/report-cards/card-1/grades') {
      return {
        'grades': [
          {
            'id': 'g-1',
            'subject_id': 'sub-1',
            'subject_name': 'Matematika',
            'score': 88.0,
            'predicate': 'A',
            'description': 'Sangat baik',
          },
        ],
      };
    }
    if (path == '/schools/s-1/report-cards/card-1/approvals') {
      return {'approvals': const []};
    }
    if (path == '/schools/s-1/academic-years') {
      return {
        'academic_years': [
          {
            'id': 'y-1',
            'name': '2026/2027',
            'starts_on': '2026-07-01',
            'ends_on': '2027-06-30',
            'is_current': true,
          },
        ],
      };
    }
    if (path == '/schools/s-1/classes') {
      return {
        'classes': [
          {
            'id': 'c-1',
            'academic_year_id': 'y-1',
            'name': 'X-A',
            'grade_level': '10',
          },
        ],
      };
    }
    if (path == '/auth/me') {
      return {
        'user': {'role': 'teacher', 'school_level': 'SMA'},
      };
    }
    throw StateError('Unexpected GET $path');
  }

  @override
  Future<Map<String, dynamic>> post(
    String path, [
    Map<String, dynamic>? body,
    Map<String, dynamic>? headers,
  ]) async {
    if (path == '/schools/s-1/report-periods') {
      createdPeriods.add(body!);
      return {
        'period': {'id': 'per-2', 'name': body['name']},
      };
    }
    if (path == '/schools/s-1/report-cards/generate') {
      return {'created': 12, 'skipped': 3};
    }
    if (path.endsWith('/grades')) {
      graded.add(body!);
      return {
        'grade': {'id': 'g-1'},
      };
    }
    if (path.endsWith('/approvals')) {
      approved.add(body!);
      return {
        'approval': {'id': 'a-1'},
      };
    }
    if (path == '/schools/s-1/imports/students/validate') {
      validatedStudents.add(body!);
      return {
        'validation': {
          'total': 2,
          'valid': 1,
          'warnings': 1,
          'rejected': 1,
          'issues': [
            {
              'row': 2,
              'field': 'nisn',
              'code': 'invalid_format',
              'message': 'NISN harus berupa 10 digit angka',
              'level': 'error',
            },
          ],
        },
      };
    }
    if (path == '/schools/s-1/imports/students/commit') {
      committedStudents.add(body!);
      return {'imported': 2, 'skipped': 0};
    }
    throw StateError('Unexpected POST $path');
  }
}

Widget _wrap(Widget screen, ApiClient api) => ProviderScope(
  overrides: [apiClientProvider.overrideWithValue(api)],
  child: MaterialApp(home: screen),
);

void main() {
  testWidgets('periode rapor tampil dan dapat dibuat', (tester) async {
    tester.view.physicalSize = const Size(1080, 3200);
    tester.view.devicePixelRatio = 3;
    addTearDown(tester.view.reset);
    final api = FakeERaportApi();
    await tester.pumpWidget(
      _wrap(const ReportPeriodsScreen(schoolId: 's-1'), api),
    );
    await tester.pumpAndSettle();
    expect(find.text('Ganjil 2026/2027'), findsOneWidget);

    await tester.tap(find.widgetWithText(FloatingActionButton, 'Periode'));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.widgetWithText(TextField, 'Nama periode'),
      'Genap 2026/2027',
    );
    await tester.tap(find.widgetWithText(FilledButton, 'Simpan'));
    await tester.pumpAndSettle();
    expect(api.createdPeriods, hasLength(1));
    expect(api.createdPeriods.first['name'], 'Genap 2026/2027');
    expect(api.createdPeriods.first['semester'], 'ganjil');
    expect(api.createdPeriods.first['academic_year_id'], 'y-1');
  });

  testWidgets('kartu rapor tampil dan dapat di-generate', (tester) async {
    tester.view.physicalSize = const Size(1080, 3200);
    tester.view.devicePixelRatio = 3;
    addTearDown(tester.view.reset);
    final api = FakeERaportApi();
    const period = ReportPeriod(
      id: 'per-1',
      name: 'Ganjil 2026/2027',
      semester: 'ganjil',
      status: 'active',
      academicYearId: 'y-1',
      startsOn: '',
      endsOn: '',
    );
    await tester.pumpWidget(
      _wrap(ReportCardsScreen(schoolId: 's-1', period: period), api),
    );
    await tester.pumpAndSettle();
    expect(find.text('Andi'), findsOneWidget);
    expect(find.textContaining('Draf'), findsOneWidget);

    await tester.tap(find.byIcon(Icons.playlist_add));
    await tester.pumpAndSettle();
    await tester.tap(find.text('X-A (10)'));
    await tester.pumpAndSettle();
    expect(find.textContaining('Rapor dibuat: 12 baru'), findsOneWidget);
  });

  testWidgets('isi nilai dan setujui rapor guru', (tester) async {
    tester.view.physicalSize = const Size(1080, 3200);
    tester.view.devicePixelRatio = 3;
    addTearDown(tester.view.reset);
    final api = FakeERaportApi();
    const card = ReportCard(
      id: 'card-1',
      studentName: 'Andi',
      className: 'X-A',
      status: 'draft',
      periodName: 'Ganjil 2026/2027',
      semester: 'ganjil',
      canApproveTeacher: true,
      editableSubjects: [EditableSubject(id: 'sub-1', name: 'Matematika')],
    );
    await tester.pumpWidget(
      _wrap(
        ReportCardDetailScreen(
          schoolId: 's-1',
          card: card,
          onChanged: () async {},
        ),
        api,
      ),
    );
    await tester.pumpAndSettle();
    expect(find.textContaining('Matematika'), findsWidgets);

    await tester.tap(
      find.widgetWithText(OutlinedButton, 'Isi nilai Matematika'),
    );
    await tester.pumpAndSettle();
    await tester.enterText(
      find.widgetWithText(TextField, 'Nilai (0-100, kosongkan untuk hapus)'),
      '95',
    );
    await tester.tap(find.widgetWithText(FilledButton, 'Simpan'));
    await tester.pumpAndSettle();
    expect(api.graded, hasLength(1));
    expect(api.graded.first['subject_id'], 'sub-1');
    expect(api.graded.first['score'], 95);

    await tester.tap(find.widgetWithText(FilledButton, 'Setujui (guru)'));
    await tester.pumpAndSettle();
    expect(api.approved, hasLength(1));
    expect(api.approved.first['role'], 'teacher');
    expect(api.approved.first['status'], 'approved');
  });

  test('parse CSV siswa melewati header dan memetakan kolom', () {
    final records = parseStudentCsv(
      'nama,nisn,nipd,nik,tgl_lahir,gender\n'
      'Andi,0011223344,9911223344,,2010-05-01,L\n'
      '\n'
      'Budi,123\n',
    );
    expect(records, hasLength(2));
    expect(records[0]['name'], 'Andi');
    expect(records[0]['nisn'], '0011223344');
    expect(records[0]['gender'], 'L');
    expect(records[1]['nisn'], '123');
    expect(records[1]['birth_date'], '');
  });

  testWidgets('impor siswa validasi menampilkan error dan menolak commit', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1080, 3200);
    tester.view.devicePixelRatio = 3;
    addTearDown(tester.view.reset);
    final api = FakeERaportApi();
    await tester.pumpWidget(
      _wrap(const SchoolImportScreen(schoolId: 's-1'), api),
    );
    await tester.pumpAndSettle();
    await tester.enterText(
      find.widgetWithText(TextField, 'Data CSV'),
      'Andi,0011223344,,,,2010-05-01,L\nBudi,123,,,,2011-01-01,P\n',
    );
    await tester.tap(find.widgetWithText(FilledButton, 'Periksa data'));
    await tester.pumpAndSettle();
    expect(api.validatedStudents, hasLength(1));
    expect(find.textContaining('Total 2'), findsOneWidget);
    expect(find.textContaining('NISN harus berupa 10 digit'), findsOneWidget);
    // Tombol commit dinonaktifkan karena ada baris error.
    final commit = tester.widget<FilledButton>(
      find.widgetWithText(FilledButton, 'Komfirmasi impor'),
    );
    expect(commit.onPressed, isNull);
  });

  test('mapping kartu rapor dan label status', () {
    final card = ReportCard.fromJson({
      'id': 'c',
      'student_name': 'S',
      'class_name': 'K',
      'status': 'principal_approved',
      'period_name': 'P',
      'semester': 'genap',
      'can_issue_document': true,
      'editable_subjects': [
        {'id': 'a', 'name': 'B'},
      ],
    });
    expect(card.statusLabel, 'Disetujui kepsek');
    expect(card.canIssueDocument, isTrue);
    expect(card.editableSubjectLabel, 'B');
  });
}

extension on ReportCard {
  String get editableSubjectLabel => editableSubjects.first.name;
}
