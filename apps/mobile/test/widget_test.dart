import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:tka_mobile/app.dart';
import 'package:tka_mobile/core/network/api_client.dart';
import 'package:tka_mobile/features/dashboard/student_dashboard.dart';
import 'package:tka_mobile/features/dashboard/student_more_screens.dart';
import 'package:tka_mobile/features/dashboard/student_repository.dart';
import 'package:tka_mobile/features/dashboard/role_dashboard.dart';

class FakeRoleApi extends ApiClient {
  FakeRoleApi(this.role, this.schools);
  final String role;
  final List<Map<String, dynamic>> schools;
  String? lastPath;

  @override
  Future<void> login(String email, String password) async {}

  @override
  Future<Map<String, dynamic>> get(
    String path, {
    Map<String, dynamic>? query,
    Map<String, dynamic>? headers,
  }) async {
    lastPath = path;
    switch (path) {
      case '/auth/me':
        return {
          'user': {'role': role},
        };
      case '/schools':
        return {'schools': schools};
      case '/schools/school-1/members':
        return {
          'members': [
            {
              'name': 'Guru Contoh',
              'email': 'guru@example.test',
              'role': 'teacher',
            },
          ],
        };
      case '/schools/school-2/classes':
        return {
          'classes': [
            {
              'name': 'Kelas B',
              'grade_level': '12',
              'academic_year_id': 'year-2',
            },
          ],
        };
      case '/schools/school-2/academic-years':
        return {
          'academic_years': [
            {
              'id': 'year-2',
              'name': '2026/2027',
              'starts_on': '2026-07-01',
              'ends_on': '2027-06-30',
              'is_current': true,
            },
          ],
        };
      case '/teacher/dashboard':
        return {
          'overview': {
            'total_packages': 2,
            'total_exams': 3,
            'total_questions': 4,
            'total_sales': 5,
          },
        };
      default:
        throw StateError('Unexpected GET $path');
    }
  }
}

class FakeStudentApi extends ApiClient {
  String? searchedToken;
  String? claimedPackage;

  @override
  Future<Map<String, dynamic>> get(
    String path, {
    Map<String, dynamic>? query,
    Map<String, dynamic>? headers,
  }) async {
    switch (path) {
      case '/cbt/lookup':
        searchedToken = headers?['X-CBT-Token'] as String?;
        return {
          'data': [
            {
              'title': 'Paket CBT',
              'exams': [
                {
                  'exam_id': 'exam-1',
                  'title': 'Ujian tersedia',
                  'duration_minutes': 30,
                  'total_questions': 10,
                  'submitted': false,
                  'score_released': false,
                  'review_available': false,
                },
                {
                  'exam_id': 'exam-2',
                  'title': 'Ujian selesai',
                  'duration_minutes': 30,
                  'total_questions': 10,
                  'submitted': true,
                  'score_released': false,
                  'review_available': false,
                  'user_exam_id': 'attempt-2',
                },
              ],
            },
          ],
        };
      case '/packages':
        return {
          'data': [
            {
              'id': 'free-1',
              'title': 'Paket Gratis',
              'description': 'Paket demo',
              'price': 0,
              'validity_days': 7,
            },
          ],
        };
      case '/packages/mine':
        return {
          'data': [
            {'id': 'owned-1', 'title': 'Paket Saya'},
          ],
        };
      case '/packages/owned-1/exams':
        return {
          'data': [
            {
              'id': 'server-exam-1',
              'title': 'Ujian Paket Saya',
              'exam_type': 'sell',
              'duration_minutes': 20,
              'total_questions': 5,
              'score_released': true,
              'review_available': true,
            },
          ],
        };
      default:
        throw StateError('Unexpected GET $path');
    }
  }

  @override
  Future<Map<String, dynamic>> post(
    String path, [
    Map<String, dynamic>? body,
    Map<String, dynamic>? headers,
  ]) async {
    claimedPackage = path;
    return {};
  }
}

class FakeMoreStudentApi extends FakeStudentApi {
  Map<String, dynamic>? rankingQuery;
  Map<String, dynamic>? profileUpdate;
  String? submittedQuote;

  @override
  Future<Map<String, dynamic>> get(
    String path, {
    Map<String, dynamic>? query,
    Map<String, dynamic>? headers,
  }) async {
    switch (path) {
      case '/rankings/global':
        rankingQuery = query;
        return {
          'items': [
            {
              'rank': 1,
              'display_name': 'Siswa Contoh',
              'school_level': 'SMA',
              'best_percentile': 98.5,
              'exams_done': 2,
              'is_current_user': true,
            },
          ],
        };
      case '/testimonials/mine':
        return {'testimonial': null};
      case '/transactions/mine':
        return {
          'data': [
            {
              'invoice_number': 'INV-1',
              'package_title': 'Paket Lama',
              'amount': 10000,
              'status': 'pending',
              'payment_url': 'https://example.test/pay',
              'expires_at': '2020-01-01T00:00:00Z',
            },
          ],
        };
      case '/settings':
        return {
          'settings': {
            'youtube_videos': [
              {'title': 'Video Belajar', 'url': 'https://youtu.be/abcdef12345'},
            ],
          },
        };
      default:
        return super.get(path, query: query, headers: headers);
    }
  }

  @override
  Future<Map<String, dynamic>> post(
    String path, [
    Map<String, dynamic>? body,
    Map<String, dynamic>? headers,
  ]) async {
    if (path == '/testimonials') {
      submittedQuote = body?['quote'] as String?;
      return {
        'testimonial': {'quote': submittedQuote, 'status': 'pending'},
      };
    }
    return super.post(path, body, headers);
  }

  @override
  Future<Map<String, dynamic>> patch(
    String path,
    Map<String, dynamic> body,
  ) async {
    if (path != '/auth/me') throw StateError('Unexpected PATCH $path');
    profileUpdate = body;
    return {'user': body};
  }
}

void main() {
  testWidgets('login membuka menu operator berdasarkan peran sekolah', (
    tester,
  ) async {
    final api = FakeRoleApi('student', [
      {
        'id': 'school-1',
        'name': 'Sekolah Satu',
        'membership_roles': ['operator'],
      },
    ]);
    await tester.pumpWidget(
      ProviderScope(
        overrides: [apiClientProvider.overrideWithValue(api)],
        child: const TkaApp(),
      ),
    );
    await tester.tap(find.text('Masuk'));
    await tester.pumpAndSettle();
    expect(find.text('Peran sekolah: Operator'), findsOneWidget);
    expect(find.text('Anggota sekolah'), findsOneWidget);
    expect(find.text('Beranda siswa'), findsNothing);
  });

  testWidgets('operator memilih sekolah dan melihat data sesuai peran', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1080, 3200);
    tester.view.devicePixelRatio = 3;
    addTearDown(tester.view.reset);
    final api = FakeRoleApi('student', [
      {
        'id': 'school-1',
        'name': 'Sekolah Satu',
        'membership_roles': ['operator', 'student'],
      },
      {
        'id': 'school-2',
        'name': 'Sekolah Dua',
        'membership_roles': ['teacher'],
      },
    ]);
    await tester.pumpWidget(
      ProviderScope(
        overrides: [apiClientProvider.overrideWithValue(api)],
        child: const MaterialApp(home: RoleDashboard()),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('Peran sekolah: Operator, Siswa'), findsOneWidget);
    await tester.tap(find.text('Anggota sekolah'));
    await tester.pumpAndSettle();
    expect(find.text('Guru Contoh'), findsOneWidget);
    await tester.pageBack();
    await tester.pumpAndSettle();
    await tester.tap(find.text('Sekolah Satu'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Sekolah Dua').last);
    await tester.pumpAndSettle();
    expect(find.text('Peran sekolah: Guru'), findsOneWidget);
    expect(find.text('Anggota sekolah'), findsNothing);
    await tester.tap(find.text('Kelas / rombel'));
    await tester.pumpAndSettle();
    expect(find.text('Kelas B'), findsOneWidget);
    expect(api.lastPath, '/schools/school-2/classes');
  });

  testWidgets('akun guru tanpa sekolah melihat ringkasan guru', (tester) async {
    final api = FakeRoleApi('teacher', []);
    await tester.pumpWidget(
      ProviderScope(
        overrides: [apiClientProvider.overrideWithValue(api)],
        child: const MaterialApp(home: RoleDashboard()),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('Menu siswa'), findsNothing);
    await tester.tap(find.text('Ringkasan guru'));
    await tester.pumpAndSettle();
    expect(find.text('3'), findsOneWidget);
    expect(api.lastPath, '/teacher/dashboard');
  });

  testWidgets('siswa mandiri tetap membuka dashboard siswa', (tester) async {
    final api = FakeRoleApi('student', []);
    await tester.pumpWidget(
      ProviderScope(
        overrides: [apiClientProvider.overrideWithValue(api)],
        child: const MaterialApp(home: RoleDashboard()),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('Beranda siswa'), findsOneWidget);
  });

  testWidgets('server lama tanpa peran sekolah menampilkan kesalahan', (
    tester,
  ) async {
    final api = FakeRoleApi('student', [
      {'id': 'school-1', 'name': 'Sekolah Satu'},
    ]);
    await tester.pumpWidget(
      ProviderScope(
        overrides: [apiClientProvider.overrideWithValue(api)],
        child: const MaterialApp(home: RoleDashboard()),
      ),
    );
    await tester.pumpAndSettle();
    expect(
      find.textContaining('Server belum menyediakan informasi peran sekolah'),
      findsOneWidget,
    );
    expect(find.text('Coba lagi'), findsOneWidget);
  });

  testWidgets('menampilkan formulir login', (tester) async {
    await tester.pumpWidget(const ProviderScope(child: TkaApp()));
    expect(find.text('Selamat datang'), findsOneWidget);
    expect(find.text('Masuk'), findsOneWidget);
  });

  testWidgets('pencarian CBT menggunakan token dan menghormati rilis nilai', (
    tester,
  ) async {
    final api = FakeStudentApi();
    await tester.pumpWidget(
      ProviderScope(
        overrides: [apiClientProvider.overrideWithValue(api)],
        child: const MaterialApp(home: StudentDashboard()),
      ),
    );
    await tester.tap(find.text('Ujian CBT'));
    await tester.pumpAndSettle();
    await tester.enterText(find.byType(TextField), ' abc123 ');
    await tester.tap(find.text('Cari ujian'));
    await tester.pumpAndSettle();

    expect(api.searchedToken, 'ABC123');
    expect(find.text('Ujian tersedia'), findsOneWidget);
    expect(find.text('Mulai'), findsOneWidget);
    expect(find.text('Nilai belum dirilis'), findsOneWidget);
    expect(find.text('Lihat hasil'), findsNothing);
  });

  testWidgets('paket gratis diklaim tanpa checkout pembayaran', (tester) async {
    final api = FakeStudentApi();
    await tester.pumpWidget(
      ProviderScope(
        overrides: [apiClientProvider.overrideWithValue(api)],
        child: const MaterialApp(home: StudentDashboard()),
      ),
    );
    await tester.tap(find.text('Katalog'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Ambil gratis'));
    await tester.pumpAndSettle();

    expect(api.claimedPackage, '/packages/free-1/claim');
    expect(find.text('Paket gratis berhasil diambil.'), findsOneWidget);
  });

  testWidgets('belajar saya memuat paket dan ujian dari server', (
    tester,
  ) async {
    final api = FakeStudentApi();
    await tester.pumpWidget(
      ProviderScope(
        overrides: [apiClientProvider.overrideWithValue(api)],
        child: const MaterialApp(home: StudentDashboard()),
      ),
    );
    await tester.tap(find.text('Belajar Saya'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Paket Saya'));
    await tester.pumpAndSettle();

    expect(find.text('Ujian Paket Saya'), findsOneWidget);
    expect(find.text('Mulai'), findsOneWidget);
  });

  test('pesanan tidak dapat dibayar setelah kedaluwarsa', () {
    final expiry = DateTime.utc(2026, 12, 31);
    final order = StudentOrder(
      invoice: 'INV',
      title: 'Paket',
      amount: 10000,
      status: 'pending',
      paymentUrl: 'https://example.test/pay',
      expiresAt: expiry,
    );
    expect(order.canPay(expiry.subtract(const Duration(seconds: 1))), isTrue);
    expect(order.isExpired(expiry), isTrue);
    expect(order.canPay(expiry), isFalse);
  });

  testWidgets('ranking memuat filter jenjang dan mode dari server', (
    tester,
  ) async {
    final api = FakeMoreStudentApi();
    await tester.pumpWidget(
      ProviderScope(
        overrides: [apiClientProvider.overrideWithValue(api)],
        child: const MaterialApp(home: StudentRankingScreen()),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('Siswa Contoh (Anda)'), findsOneWidget);
    await tester.tap(find.text('Semua'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('SMA').last);
    await tester.pumpAndSettle();
    expect(api.rankingQuery?['jenjang'], 'SMA');
  });

  testWidgets('testimoni dikirim sekali lalu menampilkan status', (
    tester,
  ) async {
    final api = FakeMoreStudentApi();
    await tester.pumpWidget(
      ProviderScope(
        overrides: [apiClientProvider.overrideWithValue(api)],
        child: const MaterialApp(home: StudentTestimonialScreen()),
      ),
    );
    await tester.pumpAndSettle();
    await tester.enterText(find.byType(TextField), '  Sangat membantu  ');
    await tester.tap(find.text('Kirim testimoni'));
    await tester.pumpAndSettle();

    expect(api.submittedQuote, 'Sangat membantu');
    expect(find.text('Testimoni Anda sudah diterima.'), findsOneWidget);
    expect(find.text('Status: pending'), findsOneWidget);
    expect(find.text('Kirim testimoni'), findsNothing);
  });

  testWidgets('riwayat pesanan menonaktifkan pembayaran kedaluwarsa', (
    tester,
  ) async {
    final api = FakeMoreStudentApi();
    await tester.pumpWidget(
      ProviderScope(
        overrides: [apiClientProvider.overrideWithValue(api)],
        child: const MaterialApp(home: StudentOrdersScreen()),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.textContaining('Kedaluwarsa'), findsOneWidget);
    expect(find.text('Bayar'), findsNothing);
    await tester.pumpWidget(const SizedBox());
  });

  testWidgets('video dimuat dari pengaturan platform', (tester) async {
    final api = FakeMoreStudentApi();
    await tester.pumpWidget(
      ProviderScope(
        overrides: [apiClientProvider.overrideWithValue(api)],
        child: const MaterialApp(home: StudentVideosScreen()),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('Video Belajar'), findsOneWidget);
  });

  testWidgets('profil mengirim perubahan tanpa mengubah jenjang SMK', (
    tester,
  ) async {
    final api = FakeMoreStudentApi();
    await tester.pumpWidget(
      ProviderScope(
        overrides: [apiClientProvider.overrideWithValue(api)],
        child: const MaterialApp(
          home: StudentProfileEditScreen(
            user: {
              'name': 'Siswa',
              'phone': '123',
              'birth_date': '',
              'school_level': 'SMK',
            },
          ),
        ),
      ),
    );
    await tester.enterText(find.byType(TextField).first, 'Nama Baru');
    await tester.ensureVisible(find.text('Simpan profil'));
    await tester.tap(find.text('Simpan profil'));
    await tester.pumpAndSettle();

    expect(api.profileUpdate?['name'], 'Nama Baru');
    expect(api.profileUpdate?.containsKey('school_level'), isFalse);
  });
}
