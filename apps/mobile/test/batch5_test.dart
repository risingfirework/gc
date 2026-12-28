import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:tka_mobile/core/network/api_client.dart';
import 'package:tka_mobile/features/dashboard/role_dashboard.dart';
import 'package:tka_mobile/features/eraport/eraport_repository.dart';
import 'package:tka_mobile/features/eraport/school_report_screen.dart';
import 'package:tka_mobile/features/teacher/teacher_verification_screen.dart';

class FakeBatch5Api extends ApiClient {
  FakeBatch5Api({
    this.verificationStatus = 'rejected',
    this.periods = const [],
    this.gradeRows = const [],
    this.cbtRows = const [],
    this.appealFails = false,
  });

  final String verificationStatus;
  final List<Map<String, dynamic>> periods;
  final List<Map<String, dynamic>> gradeRows;
  final List<Map<String, dynamic>> cbtRows;
  final bool appealFails;
  final List<Map<String, dynamic>> appeals = [];

  @override
  Future<Map<String, dynamic>> get(
    String path, {
    Map<String, dynamic>? query,
    Map<String, dynamic>? headers,
  }) async {
    if (path == '/auth/me') {
      return {
        'user': {
          'id': 'u-1',
          'name': 'Bu Guru',
          'email': 'guru@example.test',
          'role': 'teacher',
          'school_level': 'SMA',
          'email_verified': true,
          'teacher_verification_status': verificationStatus,
          'teacher_rejection_reason': 'KTP tidak terbaca',
        },
      };
    }
    if (path == '/schools/s-1/report-periods') {
      return {'periods': periods};
    }
    if (path == '/schools/s-1/report-cards/summary') {
      return {'summary': gradeRows};
    }
    if (path == '/schools/s-1/report-cards/cbt-summary') {
      return {'summary': cbtRows};
    }
    throw StateError('Unexpected GET $path');
  }

  @override
  Future<Map<String, dynamic>> post(
    String path, [
    Map<String, dynamic>? body,
    Map<String, dynamic>? headers,
  ]) async {
    if (path == '/teacher/appeal') {
      if (appealFails) throw const ApiFailure('KTP belum jelas');
      appeals.add(body!);
      return {'status': 'pending'};
    }
    throw StateError('Unexpected POST $path');
  }
}

Widget _wrap(Widget screen, ApiClient api) => ProviderScope(
  overrides: [apiClientProvider.overrideWithValue(api)],
  child: MaterialApp(home: screen),
);

void main() {
  testWidgets('verifikasi guru: status ditolak menampilkan alasan', (
    tester,
  ) async {
    final api = FakeBatch5Api();
    await tester.pumpWidget(_wrap(const TeacherVerificationScreen(), api));
    await tester.pumpAndSettle();
    expect(find.text('Status: Ditolak'), findsOneWidget);
    expect(find.textContaining('KTP tidak terbaca'), findsOneWidget);
    expect(find.text('Ajukan sanggahan'), findsOneWidget);
  });

  testWidgets('verifikasi guru: status terverifikasi tanpa form sanggahan', (
    tester,
  ) async {
    final api = FakeBatch5Api(verificationStatus: 'approved');
    await tester.pumpWidget(_wrap(const TeacherVerificationScreen(), api));
    await tester.pumpAndSettle();
    expect(find.text('Status: Terverifikasi'), findsOneWidget);
    expect(find.text('Ajukan sanggahan'), findsNothing);
  });

  testWidgets('laporan sekolah: tab rapor memakai rekap per periode', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1080, 3200);
    tester.view.devicePixelRatio = 3;
    addTearDown(tester.view.reset);
    final api = FakeBatch5Api(
      periods: const [
        {'id': 'per-1', 'name': 'Ganjil 2026', 'semester': 'ganjil'},
      ],
      gradeRows: const [
        {
          'class_name': 'X-A',
          'subject_name': 'Matematika',
          'teacher_name': 'Bu Rina',
          'count': 30,
          'average_score': 84.5,
        },
      ],
      cbtRows: const [
        {
          'exam_name': 'Tryout 1',
          'class_name': 'X-A',
          'subject_name': 'Fisika',
          'teacher_name': 'Pak Dodi',
          'count': 12,
          'average_score': 70,
        },
      ],
    );
    await tester.pumpWidget(
      _wrap(const SchoolReportScreen(schoolId: 's-1'), api),
    );
    await tester.pumpAndSettle();
    expect(find.text('Ganjil 2026'), findsOneWidget);
    expect(find.text('Bu Rina'), findsOneWidget);
    expect(find.text('84.5'), findsOneWidget);
    // Pindah ke tab rekap CBT.
    await tester.tap(find.text('Rekap CBT'));
    await tester.pumpAndSettle();
    expect(find.text('Tryout 1'), findsOneWidget);
    expect(find.text('Fisika'), findsOneWidget);
    expect(find.text('70.0'), findsOneWidget);
  });

  testWidgets('bottom-nav staf: tab Sekolah/Guru/Akun konsisten', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1080, 3200);
    tester.view.devicePixelRatio = 3;
    addTearDown(tester.view.reset);
    final api = _FakeDashboardApi();
    await tester.pumpWidget(_wrap(const RoleDashboard(), api));
    await tester.pumpAndSettle();
    // Bottom navigation dengan tiga tab muncul.
    expect(find.text('Sekolah'), findsWidgets);
    expect(find.text('Guru'), findsWidgets);
    expect(find.text('Akun'), findsWidgets);
    // Tab awal = Sekolah: dropdown sekolah terlihat, tanpa header "Beranda akun".
    expect(find.text('Beranda akun'), findsNothing);
    expect(find.textContaining('Peran sekolah:'), findsOneWidget);
    // Buka tab Guru lalu pastikan menu guru tampil.
    await tester.tap(find.text('Guru').last);
    await tester.pumpAndSettle();
    await tester.scrollUntilVisible(
      find.text('Verifikasi guru'),
      200,
      scrollable: find.byType(Scrollable).first,
    );
    await tester.pumpAndSettle();
    expect(find.text('Verifikasi guru'), findsOneWidget);
    expect(find.text('Bank soal'), findsOneWidget);
    // Tab Akun berisi profil.
    await tester.tap(find.text('Akun').last);
    await tester.pumpAndSettle();
    expect(find.text('Profil'), findsOneWidget);
  });

  test('mapping rekap laporan dan info verifikasi', () {
    final grade = ReportGradeSummaryRow.fromJson({
      'class_name': 'XI-2',
      'subject_name': 'Kimia',
      'teacher_name': 'Ibu Sari',
      'count': 25,
      'average_score': 91.25,
    });
    expect(grade.averageScore, 91.25);
    final cbt = CBTSummaryRow.fromJson({
      'exam_name': 'UTS',
      'class_name': 'X-1',
      'subject_name': 'Matematika',
      'teacher_name': 'Pak A',
      'count': 5,
      'average_score': 60,
    });
    expect(cbt.examName, 'UTS');
    final info = TeacherVerificationInfo.fromJson({
      'teacher_verification_status': 'pending',
      'email_verified': false,
    });
    expect(info.pending, isTrue);
    expect(info.emailVerified, isFalse);
    expect(info.statusLabel, 'Menunggu pemeriksaan');
  });
  testWidgets('staf tanpa akses apa pun tidak crash bottom-nav', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1080, 3200);
    tester.view.devicePixelRatio = 3;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      _wrap(const RoleDashboard(), _FakeOwnerNoSchoolApi(role: 'affiliate')),
    );
    await tester.pumpAndSettle();
    // NavigationBar butuh >=2 destination; satu tab harus tanpa bottom-nav.
    expect(find.byType(NavigationBar), findsNothing);
    expect(find.text('Akun'), findsWidgets);
    expect(tester.takeException(), isNull);
  });

  testWidgets('owner dapat tab Admin walau tanpa sekolah', (tester) async {
    tester.view.physicalSize = const Size(1080, 3200);
    tester.view.devicePixelRatio = 3;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      _wrap(const RoleDashboard(), _FakeOwnerNoSchoolApi()),
    );
    await tester.pumpAndSettle();
    // Owner kini punya dua tab: Admin + Akun (tidak crash).
    expect(find.byType(NavigationBar), findsOneWidget);
    expect(find.text('Admin'), findsWidgets);
    expect(tester.takeException(), isNull);
  });
}

/// Akun platform tanpa keanggotaan sekolah apa pun dan bukan guru.
class _FakeOwnerNoSchoolApi extends ApiClient {
  _FakeOwnerNoSchoolApi({this.role = 'owner'});
  final String role;

  @override
  Future<Map<String, dynamic>> get(
    String path, {
    Map<String, dynamic>? query,
    Map<String, dynamic>? headers,
  }) async {
    if (path == '/auth/me') {
      return {
        'user': {
          'id': 'u-9',
          'name': 'Owner',
          'email': 'owner@example.test',
          'role': role,
          'email_verified': true,
        },
      };
    }
    if (path == '/schools') return {'schools': const []};
    if (path == '/notifications/unread-count') return {'unread_count': 0};
    if (path == '/admin/dashboard') {
      return {
        'overview': {
          'total_users': 1,
          'total_students': 0,
          'total_packages': 0,
          'total_exams': 0,
          'total_transactions': 0,
          'paid_transactions': 0,
        },
      };
    }
    throw StateError('Unexpected GET $path');
  }
}

/// Memberi akun guru dengan satu keanggotaan sekolah (teacher+operator)
/// agar dashboard staf menampilkan tiga tab.
class _FakeDashboardApi extends ApiClient {
  @override
  Future<Map<String, dynamic>> get(
    String path, {
    Map<String, dynamic>? query,
    Map<String, dynamic>? headers,
  }) async {
    if (path == '/auth/me') {
      return {
        'user': {
          'id': 'u-1',
          'name': 'Guru',
          'email': 'guru@example.test',
          'role': 'teacher',
          'school_level': 'SMA',
          'email_verified': true,
          'teacher_verification_status': 'approved',
        },
      };
    }
    if (path == '/schools') {
      return {
        'schools': [
          {
            'id': 's-1',
            'name': 'SMAN 1',
            'membership_roles': ['teacher', 'operator'],
          },
        ],
      };
    }
    throw StateError('Unexpected GET $path');
  }
}
