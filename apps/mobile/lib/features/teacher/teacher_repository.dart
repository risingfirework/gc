import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/network/api_client.dart';

String _asString(dynamic value) => value?.toString() ?? '';
int _asInt(dynamic value) =>
    value is num ? value.toInt() : int.tryParse(_asString(value)) ?? 0;
double _asDouble(dynamic value) =>
    value is num ? value.toDouble() : double.tryParse(_asString(value)) ?? 0;
bool _asBool(dynamic value) =>
    value == true || _asString(value).toLowerCase() == 'true';
List<dynamic> _asList(dynamic value) => value is List ? value : const [];

class TeacherPackage {
  const TeacherPackage({
    required this.id,
    required this.title,
    required this.kode,
    required this.description,
    required this.price,
    required this.validityDays,
    required this.status,
    required this.jenjang,
    required this.examType,
    required this.salesCount,
    required this.viewCount,
  });

  final String id;
  final String title;
  final String kode;
  final String description;
  final double price;
  final int validityDays;
  final String status;
  final String jenjang;
  final String examType;
  final int salesCount;
  final int viewCount;

  bool get isActive => status == 'active';
  bool get isCBT => examType == 'cbt';

  factory TeacherPackage.fromJson(Map<String, dynamic> json) => TeacherPackage(
    id: _asString(json['id']),
    title: _asString(json['title']),
    kode: _asString(json['kode']),
    description: _asString(json['description']),
    price: _asDouble(json['price']),
    validityDays: _asInt(json['validity_days']),
    status: _asString(json['status']),
    jenjang: _asString(json['jenjang']),
    examType: _asString(json['exam_type']),
    salesCount: _asInt(json['sales_count']),
    viewCount: _asInt(json['view_count']),
  );
}

class TeacherExam {
  const TeacherExam({
    required this.id,
    required this.packageId,
    required this.title,
    required this.packageTitle,
    required this.durationMinutes,
    required this.totalQuestions,
    required this.passingScore,
    required this.status,
  });

  final String id;
  final String packageId;
  final String title;
  final String packageTitle;
  final int durationMinutes;
  final int totalQuestions;
  final double passingScore;
  final String status;

  factory TeacherExam.fromJson(Map<String, dynamic> json) => TeacherExam(
    id: _asString(json['id']),
    packageId: _asString(json['package_id']),
    title: _asString(json['title']),
    packageTitle: _asString(json['package_title']),
    durationMinutes: _asInt(json['duration_minutes']),
    totalQuestions: _asInt(json['total_questions']),
    passingScore: _asDouble(json['passing_score']),
    status: _asString(json['status']),
  );
}

class TeacherQuestion {
  const TeacherQuestion({
    required this.id,
    required this.examId,
    required this.examTitle,
    required this.subjectName,
    required this.contentText,
    required this.options,
    required this.correctAnswer,
    required this.explanationText,
    required this.status,
    this.imageUrl = '',
  });

  final String id;
  final String examId;
  final String examTitle;
  final String subjectName;
  final String contentText;
  final List<TeacherQuestionOption> options;
  final String correctAnswer;
  final String explanationText;
  final String status;
  final String imageUrl;

  factory TeacherQuestion.fromJson(Map<String, dynamic> json) =>
      TeacherQuestion(
        id: _asString(json['id']),
        examId: _asString(json['exam_id']),
        examTitle: _asString(json['exam_title']),
        subjectName: _asString(json['subject_name']),
        contentText: _asString(json['content_text']),
        options: _asList(json['options'])
            .whereType<Map<String, dynamic>>()
            .map(TeacherQuestionOption.fromJson)
            .toList(growable: false),
        correctAnswer: _asString(json['correct_answer']),
        explanationText: _asString(json['explanation_text']),
        status: _asString(json['status']),
        imageUrl: _asString(json['question_image_url']),
      );
}

class TeacherQuestionOption {
  const TeacherQuestionOption({required this.key, required this.content});
  final String key;
  final String content;

  factory TeacherQuestionOption.fromJson(Map<String, dynamic> json) =>
      TeacherQuestionOption(
        key: _asString(json['key']),
        content: _asString(json['content']),
      );

  Map<String, dynamic> toJson() => {'key': key, 'content': content};
}

class CBTPublication {
  const CBTPublication({
    required this.examId,
    required this.packageTitle,
    required this.examTitle,
    required this.jenjang,
    required this.durationMinutes,
    required this.totalQuestions,
    required this.participated,
    required this.publishPembahasan,
    required this.scoreRelease,
  });

  final String examId;
  final String packageTitle;
  final String examTitle;
  final String jenjang;
  final int durationMinutes;
  final int totalQuestions;
  final int participated;
  final bool publishPembahasan;
  final String scoreRelease;

  factory CBTPublication.fromJson(Map<String, dynamic> json) => CBTPublication(
    examId: _asString(json['exam_id']),
    packageTitle: _asString(json['package_title']),
    examTitle: _asString(json['exam_title']),
    jenjang: _asString(json['jenjang']),
    durationMinutes: _asInt(json['duration_minutes']),
    totalQuestions: _asInt(json['total_questions']),
    participated: _asInt(json['participated']),
    publishPembahasan: _asBool(json['publish_pembahasan']),
    scoreRelease: _asString(json['score_release']),
  );
}

class CBTParticipantRow {
  const CBTParticipantRow({
    required this.userExamId,
    required this.name,
    required this.email,
    required this.status,
    required this.totalScore,
    required this.passingScore,
    required this.passed,
    required this.paused,
    required this.screenLocked,
  });

  final String userExamId;
  final String name;
  final String email;
  final String status;
  final double totalScore;
  final double passingScore;
  final bool passed;
  final bool paused;
  final bool screenLocked;

  bool get submitted => status == 'submitted';

  factory CBTParticipantRow.fromJson(Map<String, dynamic> json) =>
      CBTParticipantRow(
        userExamId: _asString(json['user_exam_id']),
        name: _asString(json['name']),
        email: _asString(json['email']),
        status: _asString(json['status']),
        totalScore: _asDouble(json['total_score']),
        passingScore: _asDouble(json['passing_score']),
        passed: _asBool(json['passed']),
        paused: _asBool(json['paused']),
        screenLocked: _asBool(json['screen_locked']),
      );
}

class MasterItem {
  const MasterItem({required this.id, required this.name});
  final String id;
  final String name;

  factory MasterItem.fromJson(Map<String, dynamic> json) => MasterItem(
    id: _asString(json['id']),
    name: _asString(json['nama'] ?? json['name']),
  );
}

class TeacherMasters {
  const TeacherMasters({
    required this.levels,
    required this.kategoris,
    required this.kelas,
  });

  final List<String> levels;
  final List<MasterItem> kategoris;
  final List<MasterItem> kelas;

  static const TeacherMasters empty = TeacherMasters(
    levels: <String>['SD', 'SMP', 'SMA'],
    kategoris: [],
    kelas: [],
  );

  factory TeacherMasters.fromDashboard(Map<String, dynamic> data) =>
      TeacherMasters(
        levels: _asList(data['levels'])
            .map(_asString)
            .where((value) => value.isNotEmpty)
            .toList(growable: false),
        kategoris: _asList(data['kategoris'])
            .whereType<Map<String, dynamic>>()
            .map(MasterItem.fromJson)
            .toList(growable: false),
        kelas: _asList(data['kelas'])
            .whereType<Map<String, dynamic>>()
            .map(MasterItem.fromJson)
            .toList(growable: false),
      );
}

class TeacherRepository {
  TeacherRepository(this._api);
  final ApiClient _api;

  Future<Map<String, dynamic>> dashboard() => _api.get('/teacher/dashboard');

  Future<TeacherMasters> masters() async =>
      TeacherMasters.fromDashboard(await dashboard());

  Future<List<TeacherPackage>> packages() async {
    final data = await dashboard();
    return _asList(data['packages'])
        .whereType<Map<String, dynamic>>()
        .map(TeacherPackage.fromJson)
        .toList(growable: false);
  }

  Future<List<TeacherExam>> exams() async {
    final data = await dashboard();
    return _asList(data['exams'])
        .whereType<Map<String, dynamic>>()
        .map(TeacherExam.fromJson)
        .toList(growable: false);
  }

  Future<List<TeacherQuestion>> questions() async {
    final data = await dashboard();
    return _asList(data['questions'])
        .whereType<Map<String, dynamic>>()
        .map(TeacherQuestion.fromJson)
        .toList(growable: false);
  }

  Future<void> savePackage({
    String? id,
    required Map<String, dynamic> body,
  }) async {
    if (id == null) {
      await _api.post('/teacher/packages', body);
    } else {
      await _api.put('/teacher/packages/$id', body);
    }
  }

  Future<void> deletePackage(String id) => _api.delete('/teacher/packages/$id');

  Future<void> saveExam({
    String? id,
    required Map<String, dynamic> body,
  }) async {
    if (id == null) {
      await _api.post('/teacher/exams', body);
    } else {
      await _api.put('/teacher/exams/$id', body);
    }
  }

  Future<void> deleteExam(String id) => _api.delete('/teacher/exams/$id');

  Future<void> saveQuestion({
    String? id,
    required Map<String, dynamic> body,
  }) async {
    if (id == null) {
      await _api.post('/teacher/questions', body);
    } else {
      await _api.put('/teacher/questions/$id', body);
    }
  }

  Future<void> deleteQuestion(String id) =>
      _api.delete('/teacher/questions/$id');

  Future<List<CBTPublication>> cbtSettings() async {
    final data = await _api.get('/teacher/cbt-settings');
    return _asList(data['items'])
        .whereType<Map<String, dynamic>>()
        .map(CBTPublication.fromJson)
        .toList(growable: false);
  }

  Future<void> setCBTPublish(String examId, bool publish) => _api.patch(
    '/teacher/cbt-settings/$examId',
    {'publish_pembahasan': publish},
  );

  Future<void> setCBTScoreRelease(String examId, String mode) => _api.patch(
    '/teacher/cbt-settings/$examId/score-release',
    {'score_release': mode},
  );

  Future<List<CBTParticipantRow>> participants(String examId) async {
    final data = await _api.get('/teacher/cbt-settings/$examId/participants');
    return _asList(data['items'])
        .whereType<Map<String, dynamic>>()
        .map(CBTParticipantRow.fromJson)
        .toList(growable: false);
  }

  Future<void> resetParticipantDevice(String examId, String userExamId) =>
      _api.post(
        '/teacher/cbt-settings/$examId/participants/$userExamId/reset-device',
        {},
      );

  Future<void> resumeParticipant(String examId, String userExamId) => _api.post(
    '/teacher/cbt-settings/$examId/participants/$userExamId/resume',
    {},
  );
}

final teacherRepositoryProvider = Provider<TeacherRepository>(
  (ref) => TeacherRepository(ref.watch(apiClientProvider)),
);
