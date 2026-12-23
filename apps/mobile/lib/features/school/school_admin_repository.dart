import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/network/api_client.dart';

String _asString(dynamic value) => value?.toString() ?? '';
int _asInt(dynamic value) =>
    value is num ? value.toInt() : int.tryParse(_asString(value)) ?? 0;
bool _asBool(dynamic value) =>
    value == true || _asString(value).toLowerCase() == 'true';
List<dynamic> _asList(dynamic value) => value is List ? value : const [];

class AcademicYear {
  const AcademicYear({
    required this.id,
    required this.name,
    required this.startsOn,
    required this.endsOn,
    required this.isCurrent,
  });

  final String id;
  final String name;
  final String startsOn;
  final String endsOn;
  final bool isCurrent;

  factory AcademicYear.fromJson(Map<String, dynamic> json) => AcademicYear(
    id: _asString(json['id']),
    name: _asString(json['name']),
    startsOn: _asString(json['starts_on']),
    endsOn: _asString(json['ends_on']),
    isCurrent: _asBool(json['is_current']),
  );
}

class SchoolClass {
  const SchoolClass({
    required this.id,
    required this.academicYearId,
    required this.name,
    required this.gradeLevel,
  });

  final String id;
  final String academicYearId;
  final String name;
  final String gradeLevel;

  factory SchoolClass.fromJson(Map<String, dynamic> json) => SchoolClass(
    id: _asString(json['id']),
    academicYearId: _asString(json['academic_year_id']),
    name: _asString(json['name']),
    gradeLevel: _asString(json['grade_level']),
  );
}

class SchoolSubject {
  const SchoolSubject({
    required this.id,
    required this.code,
    required this.name,
    required this.isActive,
  });

  final String id;
  final String code;
  final String name;
  final bool isActive;

  factory SchoolSubject.fromJson(Map<String, dynamic> json) => SchoolSubject(
    id: _asString(json['id']),
    code: _asString(json['code']),
    name: _asString(json['name']),
    isActive: _asBool(json['is_active']),
  );
}

class SchoolMember {
  const SchoolMember({
    required this.id,
    required this.userId,
    required this.name,
    required this.email,
    required this.role,
    required this.status,
  });

  final String id;
  final String userId;
  final String name;
  final String email;
  final String role;
  final String status;

  bool get isActive => status == 'active';
  bool get canToggle => role == 'student' || role == 'teacher';

  factory SchoolMember.fromJson(Map<String, dynamic> json) => SchoolMember(
    id: _asString(json['id']),
    userId: _asString(json['user_id']),
    name: _asString(json['name']),
    email: _asString(json['email']),
    role: _asString(json['role']),
    status: _asString(json['status']),
  );
}

class ClassAssignments {
  const ClassAssignments({required this.students, required this.teachers});

  final List<SchoolMember> students;
  final List<ClassTeacherAssignment> teachers;

  factory ClassAssignments.fromJson(Map<String, dynamic> json) =>
      ClassAssignments(
        students: _asList(json['students'])
            .whereType<Map<String, dynamic>>()
            .map(
              (item) => SchoolMember(
                id: _asString(item['id']),
                userId: _asString(item['user_id']),
                name: _asString(item['name']),
                email: _asString(item['email']),
                role: 'student',
                status: _asString(item['status']),
              ),
            )
            .toList(growable: false),
        teachers: _asList(json['teachers'])
            .whereType<Map<String, dynamic>>()
            .map(ClassTeacherAssignment.fromJson)
            .toList(growable: false),
      );
}

class ClassTeacherAssignment {
  const ClassTeacherAssignment({
    required this.id,
    required this.userId,
    required this.name,
    required this.subjectId,
    required this.subjectName,
  });

  final String id;
  final String userId;
  final String name;
  final String subjectId;
  final String subjectName;

  factory ClassTeacherAssignment.fromJson(Map<String, dynamic> json) =>
      ClassTeacherAssignment(
        id: _asString(json['id']),
        userId: _asString(json['user_id']),
        name: _asString(json['name']),
        subjectId: _asString(json['subject_id']),
        subjectName: _asString(json['subject_name']),
      );
}

class OnboardingStep {
  const OnboardingStep({
    required this.key,
    required this.label,
    required this.done,
    required this.count,
  });

  final String key;
  final String label;
  final bool done;
  final int count;

  factory OnboardingStep.fromJson(Map<String, dynamic> json) => OnboardingStep(
    key: _asString(json['key']),
    label: _asString(json['label']),
    done: _asBool(json['done']),
    count: _asInt(json['count']),
  );
}

class OnboardingStatus {
  const OnboardingStatus({
    required this.steps,
    required this.completed,
    required this.total,
  });

  final List<OnboardingStep> steps;
  final int completed;
  final int total;

  factory OnboardingStatus.fromJson(Map<String, dynamic> json) =>
      OnboardingStatus(
        steps: _asList(json['steps'])
            .whereType<Map<String, dynamic>>()
            .map(OnboardingStep.fromJson)
            .toList(growable: false),
        completed: _asInt(json['completed']),
        total: _asInt(json['total']),
      );
}

class SchoolDomainRow {
  const SchoolDomainRow({required this.id, required this.domain});
  final String id;
  final String domain;

  factory SchoolDomainRow.fromJson(Map<String, dynamic> json) =>
      SchoolDomainRow(
        id: _asString(json['id']),
        domain: _asString(json['domain']),
      );
}

class AuditEntry {
  const AuditEntry({
    required this.action,
    required this.actorEmail,
    required this.entityType,
    required this.createdAt,
  });

  final String action;
  final String actorEmail;
  final String entityType;
  final String createdAt;

  factory AuditEntry.fromJson(Map<String, dynamic> json) => AuditEntry(
    action: _asString(json['action']),
    actorEmail: _asString(json['actor_email']),
    entityType: _asString(json['entity_type']),
    createdAt: _asString(json['created_at']),
  );
}

class SchoolAdminRepository {
  SchoolAdminRepository(this._api);
  final ApiClient _api;

  String _base(String schoolId) => '/schools/$schoolId';

  Future<List<AcademicYear>> academicYears(String schoolId) async {
    final data = await _api.get('${_base(schoolId)}/academic-years');
    return _asList(data['academic_years'])
        .whereType<Map<String, dynamic>>()
        .map(AcademicYear.fromJson)
        .toList(growable: false);
  }

  Future<void> createAcademicYear(
    String schoolId, {
    required String name,
    required String startsOn,
    required String endsOn,
    required bool isCurrent,
  }) => _api.post('${_base(schoolId)}/academic-years', {
    'name': name,
    'starts_on': startsOn,
    'ends_on': endsOn,
    'is_current': isCurrent,
  });

  Future<void> setCurrentAcademicYear(String schoolId, String yearId) =>
      _api.put('${_base(schoolId)}/academic-years/$yearId/current', {});

  Future<List<SchoolClass>> classes(
    String schoolId, {
    String academicYearId = '',
  }) async {
    final data = await _api.get(
      '${_base(schoolId)}/classes',
      query: academicYearId.isEmpty
          ? null
          : {'academic_year_id': academicYearId},
    );
    return _asList(data['classes'])
        .whereType<Map<String, dynamic>>()
        .map(SchoolClass.fromJson)
        .toList(growable: false);
  }

  Future<void> createClass(
    String schoolId, {
    required String academicYearId,
    required String name,
    required String gradeLevel,
  }) => _api.post('${_base(schoolId)}/classes', {
    'academic_year_id': academicYearId,
    'name': name,
    'grade_level': gradeLevel,
  });

  Future<List<SchoolSubject>> subjects(String schoolId) async {
    final data = await _api.get('${_base(schoolId)}/subjects');
    return _asList(data['subjects'])
        .whereType<Map<String, dynamic>>()
        .map(SchoolSubject.fromJson)
        .toList(growable: false);
  }

  Future<void> createSubject(
    String schoolId, {
    required String code,
    required String name,
  }) => _api.post('${_base(schoolId)}/subjects', {'code': code, 'name': name});

  Future<List<SchoolMember>> members(String schoolId) async {
    final data = await _api.get(
      '${_base(schoolId)}/members',
      query: const {'include_suspended': 'true'},
    );
    return _asList(data['members'])
        .whereType<Map<String, dynamic>>()
        .map(SchoolMember.fromJson)
        .toList(growable: false);
  }

  Future<void> setMemberStatus(
    String schoolId,
    String membershipId,
    String status,
  ) => _api.patch('${_base(schoolId)}/members/$membershipId/status', {
    'status': status,
  });

  Future<ClassAssignments> assignments(String schoolId, String classId) async {
    final data = await _api.get(
      '${_base(schoolId)}/classes/$classId/assignments',
    );
    return ClassAssignments.fromJson(data);
  }

  Future<void> assignStudent(String schoolId, String classId, String userId) =>
      _api.post('${_base(schoolId)}/classes/$classId/students', {
        'user_id': userId,
      });

  Future<void> assignTeacher(
    String schoolId,
    String classId,
    String userId,
    String subjectId,
  ) => _api.post('${_base(schoolId)}/classes/$classId/teachers', {
    'user_id': userId,
    'subject_id': subjectId,
  });

  Future<OnboardingStatus> onboarding(String schoolId) async {
    final data = await _api.get('${_base(schoolId)}/onboarding');
    return OnboardingStatus.fromJson(
      data['onboarding'] as Map<String, dynamic>,
    );
  }

  Future<List<SchoolDomainRow>> domains(String schoolId) async {
    final data = await _api.get('${_base(schoolId)}/domains');
    return _asList(data['domains'])
        .whereType<Map<String, dynamic>>()
        .map(SchoolDomainRow.fromJson)
        .toList(growable: false);
  }

  Future<void> addDomain(String schoolId, String domain) =>
      _api.post('${_base(schoolId)}/domains', {'domain': domain});

  Future<void> removeDomain(String schoolId, String domainId) =>
      _api.delete('${_base(schoolId)}/domains/$domainId');

  Future<void> updateBranding(
    String schoolId, {
    required String name,
    required String slug,
    required String logoUrl,
    required String primaryColor,
  }) => _api.put('${_base(schoolId)}/branding', {
    'name': name,
    'slug': slug,
    'logo_url': logoUrl,
    'primary_color': primaryColor,
  });

  Future<void> setQuestionBankMode(String schoolId, bool tenantOnly) =>
      _api.put('${_base(schoolId)}/question-bank-mode', {
        'tenant_only': tenantOnly,
      });

  Future<List<AuditEntry>> audit(String schoolId) async {
    final data = await _api.get('${_base(schoolId)}/audit');
    return _asList(data['audit_logs'])
        .whereType<Map<String, dynamic>>()
        .map(AuditEntry.fromJson)
        .toList(growable: false);
  }
}

final schoolAdminRepositoryProvider = Provider<SchoolAdminRepository>(
  (ref) => SchoolAdminRepository(ref.watch(apiClientProvider)),
);
