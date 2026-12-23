import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:tka_mobile/core/network/api_client.dart';
import 'package:tka_mobile/features/notifications/notifications_screen.dart';
import 'package:tka_mobile/features/teacher/cbt_access_screen.dart';

class FakeNotificationApi extends ApiClient {
  FakeNotificationApi({this.fail = false});

  final bool fail;
  final List<String> readCalls = [];
  bool allRead = false;

  @override
  Future<Map<String, dynamic>> get(
    String path, {
    Map<String, dynamic>? query,
    Map<String, dynamic>? headers,
  }) async {
    if (fail) throw const ApiFailure('Server bermasalah');
    if (path == '/notifications') {
      return {
        'notifications': [
          {
            'id': 'n-1',
            'title': 'Ujian tersedia',
            'body': 'Coba paket baru sekarang.',
            'created_at': DateTime.now()
                .subtract(const Duration(minutes: 5))
                .toIso8601String(),
          },
          {
            'id': 'n-2',
            'title': 'Pembahasan rilis',
            'body': 'Pembahasan sudah dibuka.',
            'read_at': DateTime.now().toIso8601String(),
            'created_at': DateTime.now()
                .subtract(const Duration(days: 2))
                .toIso8601String(),
          },
        ],
      };
    }
    throw StateError('Unexpected GET $path');
  }

  @override
  Future<Map<String, dynamic>> patch(
    String path,
    Map<String, dynamic> body,
  ) async {
    if (path == '/notifications/mark-all-read') {
      allRead = true;
      return {'ok': true};
    }
    readCalls.add(path);
    return {'ok': true};
  }
}

class FakeCBTAccessApi extends ApiClient {
  FakeCBTAccessApi();

  final List<Map<String, dynamic>> checkouts = [];

  @override
  Future<Map<String, dynamic>> get(
    String path, {
    Map<String, dynamic>? query,
    Map<String, dynamic>? headers,
  }) async {
    if (path == '/teacher/cbt-access') {
      return {
        'access': {
          'can_create_cbt': false,
          'reason': 'expired',
          'message': 'Akses berakhir, perpanjang untuk lanjut.',
          'settings': {
            'access_mode': 'paid',
            'payment_mode': 'manual',
            'payment_instructions': 'Transfer ke BCA 123 a.n. SIAP',
            'contact_info': '0812-3456-7890',
            'free_quota': 3,
            'price_amount': 150000,
            'validity_days': 30,
          },
          'entitlement': {'status': 'expired', 'free_quota_used': 3},
        },
      };
    }
    if (path == '/teacher/cbt-access/packages') {
      return {
        'items': [
          {
            'id': 'p-1',
            'name': 'Bulanan',
            'description': 'Akses 30 hari',
            'price_amount': 150000,
            'validity_days': 30,
            'active': true,
            'total_student_limit': 500,
            'daily_student_limit': 50,
          },
          {
            'id': 'p-off',
            'name': 'Nonaktif',
            'description': 'tidak dijual',
            'price_amount': 1000,
            'validity_days': 1,
            'active': false,
            'total_student_limit': 0,
            'daily_student_limit': 0,
          },
        ],
      };
    }
    if (path == '/teacher/cbt-payments') {
      return {
        'items': [
          {
            'id': 'pay-1',
            'amount': 150000,
            'currency': 'IDR',
            'status': 'rejected',
            'note': 'transfer',
            'rejection_reason': 'bukti tidak jelas',
            'package_name': 'Bulanan',
            'created_at': DateTime.now().toIso8601String(),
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
    if (path == '/teacher/cbt-access/checkout') {
      checkouts.add(body ?? {});
      return {
        'payment': {'id': 'pay-2', 'status': 'pending'},
        'payment_url': '',
        'expires_at': DateTime.now().toIso8601String(),
      };
    }
    if (path == '/teacher/cbt-payments') {
      return {
        'payment': {'id': 'pay-3', 'status': 'pending'},
      };
    }
    throw StateError('Unexpected POST $path');
  }
}

Widget _wrap(Widget screen, ApiClient api) => ProviderScope(
  overrides: [apiClientProvider.overrideWithValue(api)],
  child: MaterialApp(home: screen),
);

void main() {
  testWidgets('notifikasi tampil, tandai dibaca, hilang saat semua dibaca', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1080, 3200);
    tester.view.devicePixelRatio = 3;
    addTearDown(tester.view.reset);
    final api = FakeNotificationApi();
    await tester.pumpWidget(_wrap(const NotificationsScreen(), api));
    await tester.pumpAndSettle();
    expect(find.text('Ujian tersedia'), findsOneWidget);
    expect(find.text('Pembahasan rilis'), findsOneWidget);
    expect(find.text('Tandai semua dibaca'), findsOneWidget);

    await tester.tap(find.text('Ujian tersedia'));
    await tester.pumpAndSettle();
    expect(api.readCalls, contains('/notifications/n-1/read'));
    // Setelah satu-satunya pesan belum dibaca dibuka, tombol hilang.
    expect(find.text('Tandai semua dibaca'), findsNothing);
  });

  testWidgets('tandai semua dibaca mengirim permintaan', (tester) async {
    tester.view.physicalSize = const Size(1080, 3200);
    tester.view.devicePixelRatio = 3;
    addTearDown(tester.view.reset);
    final api = FakeNotificationApi();
    await tester.pumpWidget(_wrap(const NotificationsScreen(), api));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Tandai semua dibaca'));
    await tester.pumpAndSettle();
    expect(api.allRead, isTrue);
  });

  testWidgets('notifikasi gagal menampilkan coba lagi', (tester) async {
    final api = FakeNotificationApi(fail: true);
    await tester.pumpWidget(_wrap(const NotificationsScreen(), api));
    await tester.pumpAndSettle();
    expect(find.text('Server bermasalah'), findsOneWidget);
    expect(find.text('Coba lagi'), findsOneWidget);
  });

  testWidgets('akses CBT menampilkan status, paket aktif, dan riwayat', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1080, 3200);
    tester.view.devicePixelRatio = 3;
    addTearDown(tester.view.reset);
    final api = FakeCBTAccessApi();
    await tester.pumpWidget(_wrap(const TeacherCBTAccessScreen(), api));
    await tester.pumpAndSettle();
    expect(find.text('Akses CBT terbatas'), findsOneWidget);
    expect(find.textContaining('Akses berakhir'), findsOneWidget);
    expect(find.text('Bulanan'), findsOneWidget);
    // Paket nonaktif tidak ditampilkan.
    expect(find.text('Nonaktif'), findsNothing);
    // Riwayat menolak menampilkan alasan penolakan.
    expect(find.textContaining('Ditolak'), findsOneWidget);
    expect(find.textContaining('bukti tidak jelas'), findsOneWidget);
  });

  testWidgets('checkout paket mengirim package_id qris', (tester) async {
    tester.view.physicalSize = const Size(1080, 3200);
    tester.view.devicePixelRatio = 3;
    addTearDown(tester.view.reset);
    final api = FakeCBTAccessApi();
    await tester.pumpWidget(_wrap(const TeacherCBTAccessScreen(), api));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Beli'));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Ya'));
    await tester.pumpAndSettle();
    expect(api.checkouts, hasLength(1));
    expect(api.checkouts.first['package_id'], 'p-1');
    expect(api.checkouts.first['payment_method'], 'qris');
  });

  testWidgets('ajukan pembayaran manual butuh bukti', (tester) async {
    tester.view.physicalSize = const Size(1080, 3200);
    tester.view.devicePixelRatio = 3;
    addTearDown(tester.view.reset);
    final api = FakeCBTAccessApi();
    await tester.pumpWidget(_wrap(const TeacherCBTAccessScreen(), api));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Ajukan pembayaran manual'));
    await tester.pumpAndSettle();
    // Kosongkan bukti untuk memicu validasi.
    await tester.enterText(
      find.widgetWithText(TextField, 'Bukti / rekening tujuan'),
      '',
    );
    await tester.tap(find.widgetWithText(FilledButton, 'Simpan'));
    await tester.pumpAndSettle();
    expect(
      find.textContaining('wajib diisi'),
      findsOneWidget,
      reason: 'validasi bukti kosong harus muncul',
    );
    // Isi lalu simpan.
    await tester.enterText(
      find.widgetWithText(TextField, 'Bukti / rekening tujuan'),
      'bukti-1',
    );
    await tester.tap(find.widgetWithText(FilledButton, 'Simpan'));
    await tester.pumpAndSettle();
    expect(find.textContaining('Menunggu verifikasi'), findsOneWidget);
  });

  test('mapping paket akses CBT dan label status', () {
    final option = CBTAccessPackageOption.fromJson({
      'id': 'p-1',
      'name': 'Tahunan',
      'price_amount': 1500000,
      'validity_days': 365,
      'active': true,
    });
    expect(option.id, 'p-1');
    expect(option.price, 1500000);
    expect(option.active, isTrue);
    final payment = CBTPaymentItem(
      id: 'x',
      amount: 1,
      status: 'approved',
      note: '',
      createdAt: DateTime(2026),
    );
    expect(payment.statusLabel, 'Disetujui');
  });
}
