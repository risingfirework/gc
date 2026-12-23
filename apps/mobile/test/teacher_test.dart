import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:tka_mobile/core/network/api_client.dart';
import 'package:tka_mobile/features/teacher/teacher_repository.dart';
import 'package:tka_mobile/features/teacher/teacher_screens.dart';

class FakeTeacherApi extends ApiClient {
  FakeTeacherApi({
    this.packages = const [],
    this.exams = const [],
    this.questions = const [],
    this.participants = const [],
    this.failPackages = false,
  });

  final List<Map<String, dynamic>> packages;
  final List<Map<String, dynamic>> exams;
  final List<Map<String, dynamic>> questions;
  final List<Map<String, dynamic>> participants;
  final bool failPackages;
  final List<Map<String, dynamic>> savedPackages = [];
  final List<Map<String, dynamic>> savedQuestions = [];

  @override
  Future<Map<String, dynamic>> get(
    String path, {
    Map<String, dynamic>? query,
    Map<String, dynamic>? headers,
  }) async {
    if (path == '/teacher/dashboard') {
      if (failPackages) throw const ApiFailure('Server bermasalah');
      return {
        'packages': packages,
        'exams': exams,
        'questions': questions,
        'levels': ['SD', 'SMP', 'SMA'],
        'kategoris': [
          {'id': 'kat-1', 'nama': 'Matematika'},
        ],
        'kelas': [
          {'id': 'kel-1', 'nama': 'Kelas 9'},
        ],
      };
    }
    if (path == '/teacher/cbt-settings') {
      return {
        'items': [
          {
            'exam_id': 'exam-1',
            'exam_title': 'Tryout 1',
            'package_title': 'Paket A',
            'jenjang': 'SMA',
            'duration_minutes': 60,
            'total_questions': 20,
            'participated': 3,
            'publish_pembahasan': false,
            'score_release': 'after_finish',
          },
        ],
      };
    }
    if (path == '/teacher/cbt-settings/exam-1/participants') {
      return {'items': participants};
    }
    throw StateError('Unexpected GET $path');
  }

  @override
  Future<Map<String, dynamic>> post(
    String path, [
    Map<String, dynamic>? body,
    Map<String, dynamic>? headers,
  ]) async {
    if (path == '/teacher/packages') {
      savedPackages.add(body!);
      return {
        'package': {'id': 'pkg-new'},
      };
    }
    if (path == '/teacher/questions') {
      savedQuestions.add(body!);
      return {
        'question': {'id': 'q-new'},
      };
    }
    if (path == '/teacher/cbt-settings/exam-1/participants/u1/reset-device') {
      return {'status': 'ok'};
    }
    throw StateError('Unexpected POST $path');
  }

  @override
  Future<Map<String, dynamic>> patch(
    String path,
    Map<String, dynamic> body,
  ) async => {'status': 'ok'};
}

Widget _wrap(Widget screen, ApiClient api) => ProviderScope(
  overrides: [apiClientProvider.overrideWithValue(api)],
  child: MaterialApp(home: screen),
);

void main() {
  testWidgets('daftar paket guru menampilkan kartu dan dapat membuka form', (
    tester,
  ) async {
    final api = FakeTeacherApi(
      packages: [
        {
          'id': 'pkg-1',
          'title': 'Paket Matematika',
          'jenjang': 'SMA',
          'price': 25000,
          'validity_days': 30,
          'status': 'active',
          'exam_type': 'sell',
          'sales_count': 7,
        },
      ],
    );
    await tester.pumpWidget(_wrap(const TeacherPackagesScreen(), api));
    await tester.pumpAndSettle();

    expect(find.text('Paket Matematika'), findsOneWidget);
    expect(find.textContaining('7 terjual'), findsOneWidget);

    await tester.tap(find.text('Paket baru'));
    await tester.pumpAndSettle();
    expect(find.text('Judul paket'), findsOneWidget);
  });

  testWidgets('paket kosong menawarkan membuat paket pertama', (tester) async {
    await tester.pumpWidget(
      _wrap(const TeacherPackagesScreen(), FakeTeacherApi()),
    );
    await tester.pumpAndSettle();
    expect(
      find.text('Belum ada paket. Buat paket pertama Anda.'),
      findsOneWidget,
    );
  });

  testWidgets('gagal memuat paket menampilkan tombol coba lagi', (
    tester,
  ) async {
    await tester.pumpWidget(
      _wrap(const TeacherPackagesScreen(), FakeTeacherApi(failPackages: true)),
    );
    await tester.pumpAndSettle();
    expect(find.text('Server bermasalah'), findsOneWidget);
    expect(find.text('Coba lagi'), findsOneWidget);
  });

  testWidgets('form soal memvalidasi minimal dua opsi terisi', (tester) async {
    final api = FakeTeacherApi(
      exams: [
        {
          'id': 'exam-1',
          'package_id': 'pkg-1',
          'title': 'Tryout 1',
          'package_title': 'Paket A',
          'duration_minutes': 60,
          'total_questions': 20,
          'passing_score': 75,
          'status': 'active',
        },
      ],
    );
    await tester.pumpWidget(_wrap(const TeacherQuestionsScreen(), api));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Soal baru'));
    await tester.pumpAndSettle();

    await tester.enterText(
      find.widgetWithText(TextField, 'Teks soal'),
      '2 + 2 =',
    );
    await tester.enterText(find.widgetWithText(TextField, 'Opsi A'), '4');
    final submit = find.text('Simpan soal');
    await tester.ensureVisible(submit);
    await tester.pumpAndSettle();
    await tester.tap(submit);
    await tester.pumpAndSettle();
    final errorText = find.text('Isi minimal 2 opsi jawaban.');
    await tester.ensureVisible(errorText);
    await tester.pumpAndSettle();
    expect(errorText, findsOneWidget);
  });

  testWidgets('peserta CBT tampil dengan skor dan menu reset perangkat', (
    tester,
  ) async {
    final api = FakeTeacherApi(
      participants: [
        {
          'user_exam_id': 'u1',
          'name': 'Siswa Satu',
          'email': 'satu@example.test',
          'status': 'submitted',
          'total_score': 88.5,
          'passing_score': 75,
          'passed': true,
        },
      ],
    );
    await tester.pumpWidget(
      _wrap(
        TeacherParticipantsScreen(
          publication: const CBTPublication(
            examId: 'exam-1',
            packageTitle: 'Paket A',
            examTitle: 'Tryout 1',
            jenjang: 'SMA',
            durationMinutes: 60,
            totalQuestions: 20,
            participated: 1,
            publishPembahasan: false,
            scoreRelease: 'after_finish',
          ),
          onPublishChanged: () async {},
        ),
        api,
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('Siswa Satu'), findsOneWidget);
    expect(find.textContaining('Lulus · 88.5'), findsOneWidget);

    await tester.tap(find.byType(PopupMenuButton<String>).first);
    await tester.pumpAndSettle();
    expect(find.text('Reset perangkat'), findsOneWidget);
  });
}
