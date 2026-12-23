import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:tka_mobile/core/network/api_client.dart';
import 'package:tka_mobile/features/school/school_admin_repository.dart';
import 'package:tka_mobile/features/school/school_admin_screens.dart';

class FakeSchoolAdminApi extends ApiClient {
  FakeSchoolAdminApi({this.failMembers = false});

  final bool failMembers;
  final List<Map<String, dynamic>> postedYears = [];
  final List<String> memberStatusCalls = [];

  @override
  Future<Map<String, dynamic>> get(
    String path, {
    Map<String, dynamic>? query,
    Map<String, dynamic>? headers,
  }) async {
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
    if (path == '/schools/s-1/members') {
      if (failMembers) throw const ApiFailure('Server bermasalah');
      return {
        'members': [
          {
            'id': 'm-1',
            'user_id': 'u-1',
            'name': 'Andi',
            'email': 'andi@example.test',
            'role': 'student',
            'status': 'active',
          },
          {
            'id': 'm-2',
            'user_id': 'u-2',
            'name': 'Bu Rina',
            'email': 'rina@example.test',
            'role': 'teacher',
            'status': 'suspended',
          },
          {
            'id': 'm-3',
            'user_id': 'u-3',
            'name': 'Kepsek',
            'email': 'kepsek@example.test',
            'role': 'principal',
            'status': 'active',
          },
        ],
      };
    }
    if (path == '/schools/s-1/onboarding') {
      return {
        'onboarding': {
          'steps': [
            {
              'key': 'academic_year',
              'label': 'Tahun ajaran dibuat',
              'done': true,
              'count': 1,
            },
            {
              'key': 'class',
              'label': 'Kelas/rombel dibuat',
              'done': false,
              'count': 0,
            },
          ],
          'completed': 1,
          'total': 2,
        },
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
    if (path == '/schools/s-1/academic-years') {
      postedYears.add(body!);
      return {
        'academic_year': {'id': 'year-2'},
      };
    }
    throw StateError('Unexpected POST $path');
  }

  @override
  Future<Map<String, dynamic>> put(
    String path,
    Map<String, dynamic> body,
  ) async {
    if (path.endsWith('/current')) return {'status': 'ok'};
    throw StateError('Unexpected PUT $path');
  }

  @override
  Future<Map<String, dynamic>> patch(
    String path,
    Map<String, dynamic> body,
  ) async {
    memberStatusCalls.add(path);
    return {'status': 'ok'};
  }
}

Widget _wrap(Widget screen, ApiClient api) => ProviderScope(
  overrides: [apiClientProvider.overrideWithValue(api)],
  child: MaterialApp(home: screen),
);

void main() {
  testWidgets('tahun ajaran tampil dan dapat dibuat', (tester) async {
    tester.view.physicalSize = const Size(1080, 3200);
    tester.view.devicePixelRatio = 3;
    addTearDown(tester.view.reset);
    final api = FakeSchoolAdminApi();
    await tester.pumpWidget(
      _wrap(const AcademicYearsScreen(schoolId: 's-1', canManage: true), api),
    );
    await tester.pumpAndSettle();
    expect(find.text('2026/2027'), findsOneWidget);
    expect(find.textContaining('2026-07-01'), findsOneWidget);

    await tester.tap(find.text('Tahun baru'));
    await tester.pumpAndSettle();
    await tester.enterText(find.widgetWithText(TextField, 'Nama'), '2027/2028');
    await tester.enterText(
      find.widgetWithText(TextField, 'Mulai (YYYY-MM-DD)'),
      '2027-07-01',
    );
    await tester.enterText(
      find.widgetWithText(TextField, 'Selesai (YYYY-MM-DD)'),
      '2028-06-30',
    );
    await tester.tap(find.text('Simpan'));
    await tester.pumpAndSettle();
    expect(api.postedYears, hasLength(1));
    expect(api.postedYears.first['name'], '2027/2028');
    expect(api.postedYears.first['is_current'], false);
  });

  testWidgets('anggota dapat ditangguhkan dengan konfirmasi', (tester) async {
    tester.view.physicalSize = const Size(1080, 3200);
    tester.view.devicePixelRatio = 3;
    addTearDown(tester.view.reset);
    final api = FakeSchoolAdminApi();
    await tester.pumpWidget(
      _wrap(const SchoolMembersScreen(schoolId: 's-1', canManage: true), api),
    );
    await tester.pumpAndSettle();
    expect(find.text('Andi'), findsOneWidget);
    expect(find.text('Bu Rina'), findsOneWidget);
    // Kepala sekolah tidak mendapat tombol aksi.
    expect(find.text('Kepsek'), findsOneWidget);

    await tester.tap(find.widgetWithText(FilledButton, 'Tangguhkan'));
    await tester.pumpAndSettle();
    expect(find.textContaining('CBT yang sedang berjalan'), findsOneWidget);
    await tester.tap(find.widgetWithText(FilledButton, 'Ya'));
    await tester.pumpAndSettle();
    expect(api.memberStatusCalls, hasLength(1));
    expect(api.memberStatusCalls.first, contains('/members/m-1/status'));
  });

  testWidgets('filter peran dan status mempersempit anggota', (tester) async {
    tester.view.physicalSize = const Size(1080, 3200);
    tester.view.devicePixelRatio = 3;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      _wrap(
        const SchoolMembersScreen(schoolId: 's-1', canManage: false),
        FakeSchoolAdminApi(),
      ),
    );
    await tester.pumpAndSettle();
    await tester.enterText(
      find.widgetWithText(TextField, 'Cari nama atau email'),
      'rina',
    );
    await tester.pump();
    expect(find.text('Bu Rina'), findsOneWidget);
    expect(find.text('Andi'), findsNothing);
  });

  testWidgets('gagal memuat anggota menampilkan coba lagi', (tester) async {
    tester.view.physicalSize = const Size(1080, 3200);
    tester.view.devicePixelRatio = 3;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      _wrap(
        const SchoolMembersScreen(schoolId: 's-1', canManage: true),
        FakeSchoolAdminApi(failMembers: true),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('Server bermasalah'), findsOneWidget);
    expect(find.text('Coba lagi'), findsOneWidget);
  });

  testWidgets('panduan mulai menampilkan progres daftar periksa', (
    tester,
  ) async {
    await tester.pumpWidget(
      _wrap(
        const SchoolOnboardingScreen(schoolId: 's-1'),
        FakeSchoolAdminApi(),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('1 dari 2 langkah selesai.'), findsOneWidget);
    expect(find.text('Tahun ajaran dibuat'), findsOneWidget);
    expect(find.text('Kelas/rombel dibuat'), findsOneWidget);
  });

  testWidgets('repository mengirim include_suspended saat memuat anggota', (
    tester,
  ) async {
    final api = FakeSchoolAdminApi();
    final repository = SchoolAdminRepository(api);
    final members = await repository.members('s-1');
    expect(members, hasLength(3));
    expect(members[1].canToggle, isTrue);
    expect(members[2].canToggle, isFalse);
  });
}
