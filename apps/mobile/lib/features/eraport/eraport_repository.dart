import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/network/api_client.dart';

String _s(dynamic value) => value?.toString() ?? '';
int _i(dynamic value) =>
    value is num ? value.toInt() : int.tryParse(_s(value)) ?? 0;
double? _dOpt(dynamic value) =>
    value is num ? value.toDouble() : double.tryParse(_s(value));
bool _b(dynamic value) => value == true || _s(value).toLowerCase() == 'true';
List<dynamic> _list(dynamic value) => value is List ? value : const [];

class ReportPeriod {
  const ReportPeriod({
    required this.id,
    required this.name,
    required this.semester,
    required this.status,
    required this.academicYearId,
    required this.startsOn,
    required this.endsOn,
  });

  final String id;
  final String name;
  final String semester;
  final String status;
  final String academicYearId;
  final String startsOn;
  final String endsOn;

  factory ReportPeriod.fromJson(Map<String, dynamic> json) => ReportPeriod(
    id: _s(json['id']),
    name: _s(json['name']),
    semester: _s(json['semester']),
    status: _s(json['status']),
    academicYearId: _s(json['academic_year_id']),
    startsOn: _s(json['starts_on']),
    endsOn: _s(json['ends_on']),
  );

  String get semesterLabel => semester == 'ganjil' ? 'Ganjil' : 'Genap';
}

class EditableSubject {
  const EditableSubject({required this.id, required this.name});
  final String id;
  final String name;

  factory EditableSubject.fromJson(Map<String, dynamic> json) =>
      EditableSubject(id: _s(json['id']), name: _s(json['name']));
}

class ReportCard {
  const ReportCard({
    required this.id,
    required this.studentName,
    required this.className,
    required this.status,
    required this.periodName,
    required this.semester,
    this.nisn,
    this.editableSubjects = const [],
    this.canApproveTeacher = false,
    this.canApprovePrincipal = false,
    this.canIssueDocument = false,
  });

  final String id;
  final String studentName;
  final String className;
  final String status;
  final String periodName;
  final String semester;
  final String? nisn;
  final List<EditableSubject> editableSubjects;
  final bool canApproveTeacher;
  final bool canApprovePrincipal;
  final bool canIssueDocument;

  factory ReportCard.fromJson(Map<String, dynamic> json) => ReportCard(
    id: _s(json['id']),
    studentName: _s(json['student_name']),
    className: _s(json['class_name']),
    status: _s(json['status']),
    periodName: _s(json['period_name']),
    semester: _s(json['semester']),
    nisn: _s(json['nisn']).isEmpty ? null : _s(json['nisn']),
    editableSubjects: _list(json['editable_subjects'])
        .map((e) => EditableSubject.fromJson(e as Map<String, dynamic>))
        .toList(growable: false),
    canApproveTeacher: _b(json['can_approve_teacher']),
    canApprovePrincipal: _b(json['can_approve_principal']),
    canIssueDocument: _b(json['can_issue_document']),
  );

  String get statusLabel => switch (status) {
    'draft' => 'Draf',
    'teacher_approved' => 'Disetujui guru',
    'principal_approved' => 'Disetujui kepsek',
    'issued' => 'Terbit',
    _ => status,
  };
}

class ReportGrade {
  const ReportGrade({
    required this.id,
    required this.subjectId,
    required this.subjectName,
    this.score,
    this.predicate = '',
    this.description = '',
  });

  final String id;
  final String subjectId;
  final String subjectName;
  final double? score;
  final String predicate;
  final String description;

  factory ReportGrade.fromJson(Map<String, dynamic> json) => ReportGrade(
    id: _s(json['id']),
    subjectId: _s(json['subject_id']),
    subjectName: _s(json['subject_name']),
    score: _dOpt(json['score']),
    predicate: _s(json['predicate']),
    description: _s(json['description']),
  );
}

class ReportApproval {
  const ReportApproval({
    required this.id,
    required this.role,
    required this.status,
    required this.comment,
  });
  final String id;
  final String role;
  final String status;
  final String comment;

  factory ReportApproval.fromJson(Map<String, dynamic> json) => ReportApproval(
    id: _s(json['id']),
    role: _s(json['role']),
    status: _s(json['status']),
    comment: _s(json['comment']),
  );
}

class GenerateResult {
  const GenerateResult({required this.created, required this.skipped});
  final int created;
  final int skipped;

  factory GenerateResult.fromJson(Map<String, dynamic> json) => GenerateResult(
    created: _i(json['created']),
    skipped: _i(json['skipped']),
  );
}

class IssuedDocument {
  const IssuedDocument({
    required this.id,
    required this.documentNumber,
    this.barcodeToken = '',
  });
  final String id;
  final String documentNumber;
  final String barcodeToken;

  factory IssuedDocument.fromJson(Map<String, dynamic> json) => IssuedDocument(
    id: _s(json['id']),
    documentNumber: _s(json['document_number']),
    barcodeToken: _s(json['barcode_token']),
  );
}

class ReportGradeSummaryRow {
  const ReportGradeSummaryRow({
    required this.className,
    required this.subjectName,
    required this.teacherName,
    required this.count,
    required this.averageScore,
  });
  final String className;
  final String subjectName;
  final String teacherName;
  final int count;
  final double averageScore;

  factory ReportGradeSummaryRow.fromJson(Map<String, dynamic> json) =>
      ReportGradeSummaryRow(
        className: _s(json['class_name']),
        subjectName: _s(json['subject_name']),
        teacherName: _s(json['teacher_name']),
        count: _i(json['count']),
        averageScore: _dOpt(json['average_score']) ?? 0,
      );
}

class CBTSummaryRow {
  const CBTSummaryRow({
    required this.examName,
    required this.className,
    required this.subjectName,
    required this.teacherName,
    required this.count,
    required this.averageScore,
  });
  final String examName;
  final String className;
  final String subjectName;
  final String teacherName;
  final int count;
  final double averageScore;

  factory CBTSummaryRow.fromJson(Map<String, dynamic> json) => CBTSummaryRow(
    examName: _s(json['exam_name']),
    className: _s(json['class_name']),
    subjectName: _s(json['subject_name']),
    teacherName: _s(json['teacher_name']),
    count: _i(json['count']),
    averageScore: _dOpt(json['average_score']) ?? 0,
  );
}

class EReportRepository {
  const EReportRepository(this._api);
  final ApiClient _api;

  Future<List<ReportGradeSummaryRow>> gradeSummary(
    String schoolId,
    String periodId,
  ) async {
    final data = await _api.get(
      '/schools/$schoolId/report-cards/summary',
      query: periodId.isEmpty ? null : {'period_id': periodId},
    );
    return _list(data['summary'])
        .map((e) => ReportGradeSummaryRow.fromJson(e as Map<String, dynamic>))
        .toList(growable: false);
  }

  Future<List<CBTSummaryRow>> cbtSummary(String schoolId) async {
    final data = await _api.get('/schools/$schoolId/report-cards/cbt-summary');
    return _list(data['summary'])
        .map((e) => CBTSummaryRow.fromJson(e as Map<String, dynamic>))
        .toList(growable: false);
  }

  Future<List<ReportPeriod>> periods(String schoolId) async {
    final data = await _api.get('/schools/$schoolId/report-periods');
    return _list(data['periods'])
        .map((e) => ReportPeriod.fromJson(e as Map<String, dynamic>))
        .toList(growable: false);
  }

  Future<void> createPeriod(
    String schoolId, {
    required String academicYearId,
    required String name,
    required String semester,
    required String startsOn,
    required String endsOn,
  }) => _api.post('/schools/$schoolId/report-periods', {
    'academic_year_id': academicYearId,
    'name': name,
    'semester': semester,
    'starts_on': startsOn,
    'ends_on': endsOn,
  });

  Future<List<ReportCard>> cards(String schoolId, String periodId) async {
    final data = await _api.get(
      '/schools/$schoolId/report-cards',
      query: periodId.isEmpty ? null : {'period_id': periodId},
    );
    return _list(data['report_cards'])
        .map((e) => ReportCard.fromJson(e as Map<String, dynamic>))
        .toList(growable: false);
  }

  Future<GenerateResult> generateCards(
    String schoolId, {
    required String periodId,
    required String classId,
  }) async {
    final data = await _api.post('/schools/$schoolId/report-cards/generate', {
      'period_id': periodId,
      'class_id': classId,
    });
    return GenerateResult.fromJson(data);
  }

  Future<List<ReportGrade>> grades(String schoolId, String cardId) async {
    final data = await _api.get(
      '/schools/$schoolId/report-cards/$cardId/grades',
    );
    return _list(data['grades'])
        .map((e) => ReportGrade.fromJson(e as Map<String, dynamic>))
        .toList(growable: false);
  }

  Future<void> upsertGrade(
    String schoolId,
    String cardId, {
    required String subjectId,
    double? score,
    String predicate = '',
    String description = '',
  }) => _api.post('/schools/$schoolId/report-cards/$cardId/grades', {
    'subject_id': subjectId,
    'score': score,
    'predicate': predicate,
    'description': description,
  });

  Future<List<ReportApproval>> approvals(String schoolId, String cardId) async {
    final data = await _api.get(
      '/schools/$schoolId/report-cards/$cardId/approvals',
    );
    return _list(data['approvals'])
        .map((e) => ReportApproval.fromJson(e as Map<String, dynamic>))
        .toList(growable: false);
  }

  Future<void> approve(
    String schoolId,
    String cardId, {
    required String role,
    required String status,
    String comment = '',
  }) => _api.post('/schools/$schoolId/report-cards/$cardId/approvals', {
    'role': role,
    'status': status,
    'comment': comment,
  });

  Future<IssuedDocument> issueDocument(
    String schoolId,
    String cardId, {
    required String documentNumber,
    required String title,
    required String schoolLevel,
    required Map<String, dynamic> payload,
  }) async {
    final data = await _api
        .post('/schools/$schoolId/report-cards/$cardId/documents', {
          'document_number': documentNumber,
          'title': title,
          'school_level': schoolLevel,
          'payload': payload,
        });
    final doc = data['document'] ?? data;
    return IssuedDocument.fromJson(doc as Map<String, dynamic>);
  }
}

final eReportRepositoryProvider = Provider<EReportRepository>(
  (ref) => EReportRepository(ref.watch(apiClientProvider)),
);
