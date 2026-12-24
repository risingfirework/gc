import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:tka_mobile/core/network/api_client.dart';
import 'package:tka_mobile/features/platform/platform_repository.dart';
import 'package:tka_mobile/features/platform/platform_screens.dart';

class FakePlatformApi extends ApiClient {
  FakePlatformApi({this.failDashboard = false});

  final bool failDashboard;
  final List<String> approves = [];
  final List<(String, String)> rejects = [];
  final List<Map<String, dynamic>> subscriptions = [];
  final List<(String, String)> statuses = [];

  @override
  Future<Map<String, dynamic>> get(
    String path, {
    Map<String, dynamic>? query,
    Map<String, dynamic>? headers,
  }) async {
    if (path == '/admin/dashboard') {
      if (failDashboard) throw const ApiFailure('Server bermasalah');
      return {
        'overview': {
          'total_users': 120,
          'total_students': 80,
          'total_packages': 15,
          'total_exams': 30,
          'total_transactions': 200,
          'paid_transactions': 150,
        },
      };
    }
    if (path == '/admin/teachers/verification') {
      return {
        'items': [
          {
            'id': 't-1',
            'email': 'cina@example.test',
            'name': 'Bu Cina',
            'status': 'pending',
            'teacher_ktp': '3200000000000001',
            'school_level': 'SMA',
            'simpkb_status': 'found',
            'rejection_reason': '',
            'appeal_image': '',
          },
        ],
      };
    }
    if (path == '/admin/cbt-payments') {
      return {
        'items': [
          {
            'id': 'pay-1',
            'user_name': 'Pak Guru',
            'user_email': 'guru@example.test',
            'amount': 150000,
            'status': 'pending',
            'note': 'transfer BCA',
            'package_name': 'Bulanan',
            'rejection_reason': '',
          },
        ],
      };
    }
    if (path == '/admin/school-subscriptions') {
      return {
        'subscriptions': [
          {
            'school_id': 'sc-1',
            'school_name': 'SMAN 1',
            'status': 'active',
            'configured': true,
            'plan_name': 'Pilot',
            'student_limit': 100,
            'teacher_limit': 20,
            'students': 42,
            'teachers': 5,
            'expires_at': '2027-01-01T00:00:00Z',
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
    if (RegExp(r'^/admin/teachers/[^/]+/verify$').hasMatch(path)) {
      approves.add(path);
      return {'status': 'approved'};
    }
    final rejectMatch = RegExp(
      r'^/admin/teachers/([^/]+)/reject$',
    ).firstMatch(path);
    if (rejectMatch != null) {
      rejects.add((rejectMatch.group(1)!, body?['reason']?.toString() ?? ''));
      return {'status': 'rejected'};
    }
    final payApprove = RegExp(
      r'^/admin/cbt-payments/([^/]+)/approve$',
    ).firstMatch(path);
    if (payApprove != null) {
      approves.add(path);
      return {
        'payment': {'id': payApprove.group(1)},
      };
    }
    final payReject = RegExp(
      r'^/admin/cbt-payments/([^/]+)/reject$',
    ).firstMatch(path);
    if (payReject != null) {
      rejects.add((payReject.group(1)!, body?['reason']?.toString() ?? ''));
      return {
        'payment': {'id': payReject.group(1)},
      };
    }
    throw StateError('Unexpected POST $path');
  }

  @override
  Future<Map<String, dynamic>> put(
    String path,
    Map<String, dynamic> body,
  ) async {
    if (path.startsWith('/admin/school-subscriptions/')) {
      subscriptions.add({'path': path, ...body});
      return {'status': 'ok'};
    }
    throw StateError('Unexpected PUT $path');
  }

  @override
  Future<Map<String, dynamic>> patch(
    String path,
    Map<String, dynamic> body,
  ) async {
    if (path.contains('/status')) {
      statuses.add((path, body['status'].toString()));
      return {'status': 'ok'};
    }
    throw StateError('Unexpected PATCH $path');
  }
}

Widget _wrap(Widget screen, ApiClient api) => ProviderScope(
  overrides: [apiClientProvider.overrideWithValue(api)],
  child: MaterialApp(home: screen),
);

void main() {
  testWidgets('beranda admin menampilkan ringkasan & menu sesuai peran', (
    tester,
  ) async {
    final api = FakePlatformApi();
    await tester.pumpWidget(
      _wrap(const PlatformAdminScreen(role: 'owner'), api),
    );
    await tester.pumpAndSettle();
    expect(find.text('120'), findsOneWidget);
    expect(find.text('Verifikasi guru'), findsOneWidget);
    expect(find.text('Verifikasi bayar CBT'), findsOneWidget);
    expect(find.text('Langganan sekolah'), findsOneWidget);
  });

  testWidgets('peran finance tanpa akses konten: langganan disembunyikan', (
    tester,
  ) async {
    final api = FakePlatformApi();
    await tester.pumpWidget(
      _wrap(const PlatformAdminScreen(role: 'finance'), api),
    );
    await tester.pumpAndSettle();
    expect(find.text('Verifikasi bayar CBT'), findsOneWidget);
    expect(find.text('Verifikasi guru'), findsNothing);
    expect(find.text('Langganan sekolah'), findsNothing);
  });

  testWidgets('verifikasi guru: setujui dengan konfirmasi', (tester) async {
    tester.view.physicalSize = const Size(1080, 3200);
    tester.view.devicePixelRatio = 3;
    addTearDown(tester.view.reset);
    final api = FakePlatformApi();
    await tester.pumpWidget(_wrap(const TeacherVerificationAdminScreen(), api));
    await tester.pumpAndSettle();
    expect(find.text('Bu Cina'), findsOneWidget);
    expect(find.textContaining('SIMPKB found'), findsOneWidget);
    await tester.tap(find.byIcon(Icons.check_circle_outline).first);
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Ya'));
    await tester.pumpAndSettle();
    expect(api.approves, contains('/admin/teachers/t-1/verify'));
  });

  testWidgets('verifikasi guru: tolak meminta alasan', (tester) async {
    tester.view.physicalSize = const Size(1080, 3200);
    tester.view.devicePixelRatio = 3;
    addTearDown(tester.view.reset);
    final api = FakePlatformApi();
    await tester.pumpWidget(_wrap(const TeacherVerificationAdminScreen(), api));
    await tester.pumpAndSettle();
    await tester.tap(find.byIcon(Icons.cancel_outlined).first);
    await tester.pumpAndSettle();
    expect(find.text('Alasan menolak'), findsOneWidget);
    await tester.enterText(
      find.widgetWithText(TextField, 'Alasan'),
      'KTP buram',
    );
    await tester.tap(find.widgetWithText(FilledButton, 'Kirim'));
    await tester.pumpAndSettle();
    expect(api.rejects, contains(('t-1', 'KTP buram')));
  });

  testWidgets('verifikasi bayar CBT: approve & tampilkan nominal', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1080, 3200);
    tester.view.devicePixelRatio = 3;
    addTearDown(tester.view.reset);
    final api = FakePlatformApi();
    await tester.pumpWidget(_wrap(const CBTPaymentAdminScreen(), api));
    await tester.pumpAndSettle();
    expect(find.textContaining('Rp 150.000'), findsOneWidget);
    expect(find.textContaining('Bulanan'), findsOneWidget);
    await tester.tap(find.byIcon(Icons.check_circle_outline).first);
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Ya'));
    await tester.pumpAndSettle();
    expect(api.approves, contains('/admin/cbt-payments/pay-1/approve'));
  });

  testWidgets('langganan sekolah: edit mengirim payload lengkap', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1080, 6400);
    tester.view.devicePixelRatio = 3;
    addTearDown(tester.view.reset);
    final api = FakePlatformApi();
    await tester.pumpWidget(_wrap(const SchoolSubscriptionAdminScreen(), api));
    await tester.pumpAndSettle();
    expect(find.text('SMAN 1'), findsOneWidget);
    expect(find.textContaining('Siswa 42/100'), findsOneWidget);
    await tester.tap(find.byIcon(Icons.more_vert).first);
    await tester.pumpAndSettle();
    await tester.tap(find.text('Ubah langganan'));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.widgetWithText(TextField, 'Batas siswa'),
      '150',
    );
    await tester.tap(find.widgetWithText(FilledButton, 'Simpan langganan'));
    await tester.pumpAndSettle();
    expect(api.subscriptions, hasLength(1));
    final payload = api.subscriptions.first;
    expect(payload['path'], '/admin/school-subscriptions/sc-1');
    expect(payload['plan_name'], 'Pilot');
    expect(payload['student_limit'], 150);
    expect(payload['teacher_limit'], 20);
    expect((payload['expires_at'] as String).endsWith('Z'), isTrue);
  });

  testWidgets('langganan sekolah: ubah status ke suspended', (tester) async {
    tester.view.physicalSize = const Size(1080, 3200);
    tester.view.devicePixelRatio = 3;
    addTearDown(tester.view.reset);
    final api = FakePlatformApi();
    await tester.pumpWidget(_wrap(const SchoolSubscriptionAdminScreen(), api));
    await tester.pumpAndSettle();
    await tester.tap(find.byIcon(Icons.more_vert).first);
    await tester.pumpAndSettle();
    await tester.tap(find.text('Ubah status'));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Ya'));
    await tester.pumpAndSettle();
    expect(api.statuses, contains(('/admin/schools/sc-1/status', 'suspended')));
  });

  testWidgets('dashboard admin gagal menampilkan coba lagi', (tester) async {
    final api = FakePlatformApi(failDashboard: true);
    await tester.pumpWidget(
      _wrap(const PlatformAdminScreen(role: 'admin'), api),
    );
    await tester.pumpAndSettle();
    expect(find.text('Server bermasalah'), findsOneWidget);
    expect(find.text('Coba lagi'), findsOneWidget);
  });

  test('mapping baris platform', () {
    final v = TeacherVerificationRow.fromJson({
      'id': 'x',
      'status': 'rejected',
      'rejection_reason': 'buram',
      'appeal_image': 'data:image/png;base64,AAA',
    });
    expect(v.statusLabel, 'Ditolak');
    expect(v.hasAppeal, isTrue);
    final p = CBTAdminPayment.fromJson({
      'id': 'y',
      'amount': 50000,
      'status': 'cancelled',
    });
    expect(p.statusLabel, 'Dibatalkan');
    final s = SchoolSubscriptionRow.fromJson({
      'school_id': 'z',
      'configured': false,
      'expires_at': null,
    });
    expect(s.configured, isFalse);
    expect(s.expiresAt, isNull);
  });
}
