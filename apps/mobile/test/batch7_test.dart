import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:tka_mobile/core/network/api_client.dart';
import 'package:tka_mobile/features/school/school_attendance_screens.dart';
import 'package:tka_mobile/features/school/school_billing_repository.dart';
import 'package:tka_mobile/features/school/school_billing_screen.dart';
import 'package:tka_mobile/features/school/schedule_admin_screen.dart';
import 'package:tka_mobile/features/teacher/journal_screens.dart';

class FakeBatch7Api extends ApiClient {
  FakeBatch7Api({this.failBilling = false});

  final bool failBilling;
  final List<Map<String, dynamic>> checkouts = [];
  final List<Map<String, dynamic>> attendanceSaves = [];
  final List<Map<String, dynamic>> teacherAttendanceSaves = [];
  final List<Map<String, dynamic>> journalCreates = [];
  final List<Map<String, dynamic>> scheduleSaves = [];
  String journalPathDeleted = '';

  @override
  Future<Map<String, dynamic>> get(
    String path, {
    Map<String, dynamic>? query,
    Map<String, dynamic>? headers,
  }) async {
    if (path == '/schools/packages') {
      if (failBilling) throw const ApiFailure('Server bermasalah');
      return {
        'packages': [
          {
            'id': 'pkg-1',
            'name': 'Paket Sekolah Dasar',
            'description': 'Untuk SD',
            'price_amount': 500000,
            'currency': 'IDR',
            'validity_days': 365,
            'student_limit': 500,
            'teacher_limit': 50,
            'active': true,
            'sort_order': 1,
          },
        ],
      };
    }
    if (path == '/schools/s-1/billing') {
      return {
        'status': {
          'school_id': 's-1',
          'school_status': 'active',
          'plan_name': 'Standard',
          'student_limit': 500,
          'teacher_limit': 50,
          'expires_at': '2027-01-01T00:00:00Z',
          'students': 120,
          'teachers': 12,
          'active': true,
        },
      };
    }
    if (path == '/schools/s-1/billing/orders') {
      return {
        'orders': [
          {
            'id': 'ord-1',
            'package_name': 'Paket Sekolah Dasar',
            'invoice_number': 'INV-1',
            'amount': 500000,
            'currency': 'IDR',
            'validity_days': 365,
            'status': 'pending',
            'payment_url': 'https://pay.example.test/inv-1',
            'expires_at': '2026-02-01T00:00:00Z',
            'paid_at': '',
            'period_start': '2026-01-01',
            'period_end': '2027-01-01',
            'created_at': '2026-01-01T10:00:00Z',
          },
        ],
      };
    }
    if (path == '/schools/s-1/academic-years') {
      return {
        'academic_years': [
          {
            'id': 'year-1',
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
            'academic_year_id': 'year-1',
            'name': 'IX-A',
            'grade_level': '9',
          },
        ],
      };
    }
    if (path == '/schools/s-1/attendance') {
      return {
        'sheet': {
          'class_id': 'c-1',
          'date': query?['date'] ?? '2026-01-05',
          'entries': [
            {
              'student_user_id': 'u-1',
              'name': 'Andi',
              'email': 'andi@example.test',
              'status': 'present',
              'note': '',
            },
            {
              'student_user_id': 'u-2',
              'name': 'Bini',
              'email': 'bini@example.test',
              'status': 'sick',
              'note': '',
            },
          ],
        },
        'can_record': true,
      };
    }
    if (path == '/schools/s-1/attendance/summary') {
      return {
        'summary': [
          {
            'name': 'Andi',
            'present': 18,
            'sick': 1,
            'permission': 0,
            'absent': 1,
            'recorded': 20,
          },
        ],
      };
    }
    if (path == '/schools/s-1/teacher-attendance') {
      return {
        'sheet': {
          'date': query?['date'] ?? '2026-01-05',
          'entries': [
            {
              'teacher_user_id': 't-1',
              'name': 'Bu Rina',
              'email': 'rina@example.test',
              'role': 'teacher',
              'status': 'present',
              'note': '',
            },
          ],
        },
        'can_record': true,
      };
    }
    if (path == '/schools/s-1/teacher-attendance/summary') {
      return {
        'summary': [
          {
            'name': 'Bu Rina',
            'present': 19,
            'sick': 0,
            'permission': 1,
            'absent': 0,
            'recorded': 20,
          },
        ],
      };
    }
    if (path == '/teacher/journal-assignments') {
      return {
        'assignments': [
          {
            'class_id': 'c-1',
            'class_name': 'IX-A',
            'school_id': 's-1',
            'school_name': 'SMP 1',
            'subject_id': 'sub-1',
            'subject_name': 'Matematika',
          },
        ],
      };
    }
    if (path == '/teacher/journals') {
      return {
        'journals': [
          {
            'id': 'j-1',
            'class_id': 'c-1',
            'class_name': 'IX-A',
            'subject_id': 'sub-1',
            'subject_name': 'Matematika',
            'lesson_date': '2026-01-05',
            'period_start': 1,
            'period_count': 2,
            'material': 'Aljabar',
            'activity': 'Latihan',
            'note': '',
            'absent_students': '',
          },
        ],
      };
    }
    if (path == '/teacher/schedule') {
      return {
        'slots': [
          {
            'id': 'sl-1',
            'class_id': 'c-1',
            'class_name': 'IX-A',
            'subject_id': 'sub-1',
            'subject_name': 'Matematika',
            'teacher_user_id': 't-1',
            'teacher_name': 'Bu Rina',
            'day_of_week': 1,
            'period_start': 1,
            'period_count': 2,
            'room': 'R-7',
            'note': '',
          },
        ],
      };
    }
    if (path == '/schools/s-1/schedule') {
      return {
        'slots': [
          {
            'id': 'sl-1',
            'class_id': 'c-1',
            'class_name': 'IX-A',
            'subject_id': 'sub-1',
            'subject_name': 'Matematika',
            'teacher_user_id': 't-1',
            'teacher_name': 'Bu Rina',
            'day_of_week': 1,
            'period_start': 1,
            'period_count': 2,
            'room': 'R-7',
            'note': '',
          },
        ],
      };
    }
    if (path == '/schools/s-1/subjects') {
      return {
        'subjects': [
          {'id': 'sub-1', 'name': 'Matematika', 'is_active': true},
        ],
      };
    }
    if (path == '/schools/s-1/members') {
      return {
        'members': [
          {
            'id': 'm-2',
            'user_id': 't-1',
            'name': 'Bu Rina',
            'email': 'rina@example.test',
            'role': 'teacher',
            'status': 'active',
          },
        ],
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
    if (path == '/schools/s-1/billing/checkout') {
      checkouts.add(body!);
      return {
        'order': {
          'id': 'ord-2',
          'package_name': 'Paket Sekolah Dasar',
          'invoice_number': 'INV-2',
          'amount': 500000,
          'currency': 'IDR',
          'validity_days': 365,
          'status': 'pending',
          'payment_url': 'https://pay.example.test/inv-2',
          'expires_at': '2026-03-01T00:00:00Z',
          'paid_at': '',
          'period_start': '',
          'period_end': '',
          'created_at': '2026-02-01T10:00:00Z',
        },
      };
    }
    if (path == '/teacher/journals') {
      journalCreates.add(body!);
      return {
        'journal': {'id': 'j-2'},
      };
    }
    throw StateError('Unexpected POST $path');
  }

  @override
  Future<Map<String, dynamic>> put(
    String path,
    Map<String, dynamic> body,
  ) async {
    if (path == '/schools/s-1/attendance') {
      attendanceSaves.add(body);
      return {'saved': (body['entries'] as List).length};
    }
    if (path == '/schools/s-1/teacher-attendance') {
      teacherAttendanceSaves.add(body);
      return {'saved': (body['entries'] as List).length};
    }
    if (path == '/schools/s-1/schedule') {
      scheduleSaves.add(body);
      return {'slots': body['slots']};
    }
    throw StateError('Unexpected PUT $path');
  }

  @override
  Future<Map<String, dynamic>> patch(
    String path,
    Map<String, dynamic> body,
  ) async {
    if (path.startsWith('/teacher/journals/')) {
      return {
        'journal': {'id': path.split('/').last},
      };
    }
    throw StateError('Unexpected PATCH $path');
  }

  @override
  Future<Map<String, dynamic>> delete(String path) async {
    if (path.startsWith('/teacher/journals/')) {
      journalPathDeleted = path;
      return {'status': 'ok'};
    }
    throw StateError('Unexpected DELETE $path');
  }
}

Widget _wrap(Widget screen, ApiClient api) => ProviderScope(
  overrides: [apiClientProvider.overrideWithValue(api)],
  child: MaterialApp(home: screen),
);

void _sizeView(WidgetTester tester) {
  tester.view.physicalSize = const Size(1080, 3200);
  tester.view.devicePixelRatio = 3;
  addTearDown(tester.view.reset);
}

void main() {
  testWidgets('langganan sekolah menampilkan status, paket, dan order', (
    tester,
  ) async {
    _sizeView(tester);
    final api = FakeBatch7Api();
    await tester.pumpWidget(
      _wrap(const SchoolBillingScreen(schoolId: 's-1'), api),
    );
    await tester.pumpAndSettle();
    expect(find.text('Standard'), findsOneWidget);
    expect(find.textContaining('Siswa 120/500'), findsOneWidget);
    expect(find.text('Paket Sekolah Dasar'), findsOneWidget);
    expect(find.textContaining('Rp 500.000'), findsWidgets);
    expect(find.textContaining('INV-1 · pending'), findsOneWidget);

    await tester.tap(find.text('Beli'));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Ya'));
    await tester.pumpAndSettle();
    expect(api.checkouts, hasLength(1));
    expect(api.checkouts.first['package_id'], 'pkg-1');
    // Dialog pembayaran menampilkan payment_url.
    expect(
      find.textContaining('https://pay.example.test/inv-2'),
      findsOneWidget,
    );
  });

  testWidgets('langganan gagal memuat menampilkan coba lagi', (tester) async {
    _sizeView(tester);
    await tester.pumpWidget(
      _wrap(
        const SchoolBillingScreen(schoolId: 's-1'),
        FakeBatch7Api(failBilling: true),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('Server bermasalah'), findsOneWidget);
    expect(find.text('Coba lagi'), findsOneWidget);
  });

  testWidgets('absensi siswa merender sheet dan dapat disimpan', (
    tester,
  ) async {
    _sizeView(tester);
    final api = FakeBatch7Api();
    await tester.pumpWidget(
      _wrap(const StudentAttendanceScreen(schoolId: 's-1'), api),
    );
    await tester.pumpAndSettle();
    expect(find.text('Andi'), findsOneWidget);
    expect(find.text('Bini'), findsOneWidget);
    expect(find.text('IX-A'), findsOneWidget);

    await tester.tap(find.text('Simpan absensi'));
    await tester.pumpAndSettle();
    expect(api.attendanceSaves, hasLength(1));
    final entries = api.attendanceSaves.first['entries'] as List;
    expect(entries.first['student_user_id'], 'u-1');
    expect(entries.first['status'], 'present');
  });

  testWidgets('tab rekap absensi siswa menampilkan tabel', (tester) async {
    _sizeView(tester);
    await tester.pumpWidget(
      _wrap(const StudentAttendanceScreen(schoolId: 's-1'), FakeBatch7Api()),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.text('Rekap'));
    await tester.pumpAndSettle();
    expect(find.textContaining('Mulai:'), findsOneWidget);
    await tester.tap(find.textContaining('Mulai:'));
    await tester.pumpAndSettle();
    expect(find.text('18'), findsOneWidget);
    expect(find.text('20'), findsOneWidget);
  });

  testWidgets('absensi guru merender sheet dan dapat disimpan', (tester) async {
    _sizeView(tester);
    final api = FakeBatch7Api();
    await tester.pumpWidget(
      _wrap(const TeacherAttendanceScreen(schoolId: 's-1'), api),
    );
    await tester.pumpAndSettle();
    expect(find.text('Bu Rina'), findsOneWidget);
    expect(find.textContaining('teacher · rina@example.test'), findsOneWidget);

    await tester.tap(find.text('Simpan absensi'));
    await tester.pumpAndSettle();
    expect(api.teacherAttendanceSaves, hasLength(1));
    final entries = api.teacherAttendanceSaves.first['entries'] as List;
    expect(entries.first['teacher_user_id'], 't-1');
  });

  testWidgets('jurnal mengajar menampilkan daftar dan dapat dibuat', (
    tester,
  ) async {
    _sizeView(tester);
    final api = FakeBatch7Api();
    await tester.pumpWidget(_wrap(const TeachingJournalScreen(), api));
    await tester.pumpAndSettle();
    expect(find.text('IX-A · Matematika'), findsOneWidget);
    expect(find.textContaining('Aljabar'), findsOneWidget);

    await tester.tap(find.text('Jurnal baru'));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.widgetWithText(TextField, 'Materi'),
      'Geometri',
    );
    await tester.enterText(
      find.widgetWithText(TextField, 'Kegiatan'),
      'Diskusi',
    );
    await tester.enterText(find.widgetWithText(TextField, 'Catatan'), '-');
    await tester.tap(find.widgetWithText(FilledButton, 'Simpan'));
    await tester.pumpAndSettle();
    expect(api.journalCreates, hasLength(1));
    expect(api.journalCreates.first['class_id'], 'c-1');
    expect(api.journalCreates.first['subject_id'], 'sub-1');
    expect(api.journalCreates.first['period_count'], 2);
  });

  testWidgets('hapus jurnal memakai dialog konfirmasi lalu DELETE', (
    tester,
  ) async {
    _sizeView(tester);
    final api = FakeBatch7Api();
    await tester.pumpWidget(_wrap(const TeachingJournalScreen(), api));
    await tester.pumpAndSettle();
    await tester.tap(find.byType(PopupMenuButton<String>));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Hapus'));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Ya'));
    await tester.pumpAndSettle();
    expect(api.journalPathDeleted, '/teacher/journals/j-1');
  });

  testWidgets('jadwal guru merender slot per hari', (tester) async {
    _sizeView(tester);
    await tester.pumpWidget(
      _wrap(const TeacherScheduleScreen(), FakeBatch7Api()),
    );
    await tester.pumpAndSettle();
    expect(find.text('Senin'), findsOneWidget);
    expect(find.text('Matematika · IX-A'), findsOneWidget);
    expect(find.textContaining('Ruang R-7'), findsOneWidget);
  });

  testWidgets('editor jadwal KBM dapat menambah slot lalu simpan semua', (
    tester,
  ) async {
    _sizeView(tester);
    final api = FakeBatch7Api();
    await tester.pumpWidget(
      _wrap(const ScheduleAdminScreen(schoolId: 's-1'), api),
    );
    await tester.pumpAndSettle();
    expect(find.text('IX-A'), findsOneWidget);
    expect(find.text('Matematika'), findsOneWidget);
    expect(find.textContaining('Bu Rina'), findsOneWidget);

    await tester.tap(find.text('Slot baru'));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Tambahkan'));
    await tester.pumpAndSettle();
    // Setelah ada perubahan, tombol hapus muncul; simpan mengirim dua slot.
    await tester.tap(find.widgetWithText(FilledButton, 'Simpan semua'));
    await tester.pumpAndSettle();
    expect(api.scheduleSaves, hasLength(1));
    final slots = api.scheduleSaves.first['slots'] as List;
    expect(slots, hasLength(2));
    expect(slots.last['subject_id'], 'sub-1');
    expect(slots.last['teacher_user_id'], 't-1');
  });

  testWidgets('editor jadwal KBM menampilkan pesan bentrok 409', (
    tester,
  ) async {
    _sizeView(tester);
    final conflictApi = _ConflictApi();
    await tester.pumpWidget(
      _wrap(const ScheduleAdminScreen(schoolId: 's-1'), conflictApi),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.text('Slot baru'));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Tambahkan'));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Simpan semua'));
    await tester.pumpAndSettle();
    expect(find.textContaining('Bentrok'), findsOneWidget);
    expect(conflictApi.scheduleSaves, hasLength(1));
  });

  test('repository billing memetakan order dan checkout', () async {
    final api = FakeBatch7Api();
    final repo = SchoolBillingRepository(api);
    final orders = await repo.orders('s-1');
    expect(orders.single.canPay, isTrue);
    expect(orders.single.invoiceNumber, 'INV-1');
    final order = await repo.checkout('s-1', 'pkg-1');
    expect(order.paymentUrl, 'https://pay.example.test/inv-2');
  });
}

class _ConflictApi extends FakeBatch7Api {
  _ConflictApi() : super();

  @override
  Future<Map<String, dynamic>> put(
    String path,
    Map<String, dynamic> body,
  ) async {
    if (path == '/schools/s-1/schedule') {
      scheduleSaves.add(body);
      throw const ApiFailure('Slot bentrok dengan jam lain.', statusCode: 409);
    }
    return super.put(path, body);
  }
}
