import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/network/api_client.dart';

String _s(dynamic value) => value?.toString() ?? '';
int _i(dynamic value) =>
    value is num ? value.toInt() : int.tryParse(_s(value)) ?? 0;
List<dynamic> _list(dynamic value) => value is List ? value : const [];

/// Peran yang boleh membuka menu admin platform.
const platformAdminRoles = {'owner', 'admin', 'finance'};

class PlatformOverview {
  const PlatformOverview({
    required this.totalUsers,
    required this.totalStudents,
    required this.totalPackages,
    required this.totalExams,
    required this.totalTransactions,
    required this.paidTransactions,
  });

  final int totalUsers;
  final int totalStudents;
  final int totalPackages;
  final int totalExams;
  final int totalTransactions;
  final int paidTransactions;

  factory PlatformOverview.fromJson(Map<String, dynamic> json) =>
      PlatformOverview(
        totalUsers: _i(json['total_users']),
        totalStudents: _i(json['total_students']),
        totalPackages: _i(json['total_packages']),
        totalExams: _i(json['total_exams']),
        totalTransactions: _i(json['total_transactions']),
        paidTransactions: _i(json['paid_transactions']),
      );
}

class TeacherVerificationRow {
  const TeacherVerificationRow({
    required this.id,
    required this.email,
    required this.name,
    required this.status,
    required this.ktp,
    required this.schoolLevel,
    required this.simpkbStatus,
    required this.rejectionReason,
    required this.hasAppeal,
  });

  final String id;
  final String email;
  final String name;
  final String status;
  final String ktp;
  final String schoolLevel;
  final String simpkbStatus;
  final String rejectionReason;
  final bool hasAppeal;

  factory TeacherVerificationRow.fromJson(Map<String, dynamic> json) =>
      TeacherVerificationRow(
        id: _s(json['id']),
        email: _s(json['email']),
        name: _s(json['name']),
        status: _s(json['status']),
        ktp: _s(json['teacher_ktp']),
        schoolLevel: _s(json['school_level']),
        simpkbStatus: _s(json['simpkb_status']),
        rejectionReason: _s(json['rejection_reason']),
        hasAppeal: _s(json['appeal_image']).isNotEmpty,
      );

  String get statusLabel => switch (status) {
    'pending' => 'Menunggu',
    'rejected' => 'Ditolak',
    'approved' => 'Disetujui',
    _ => status,
  };
}

class CBTAdminPayment {
  const CBTAdminPayment({
    required this.id,
    required this.userName,
    required this.userEmail,
    required this.amount,
    required this.status,
    required this.note,
    required this.packageName,
    required this.rejectionReason,
  });

  final String id;
  final String userName;
  final String userEmail;
  final int amount;
  final String status;
  final String note;
  final String packageName;
  final String rejectionReason;

  factory CBTAdminPayment.fromJson(Map<String, dynamic> json) =>
      CBTAdminPayment(
        id: _s(json['id']),
        userName: _s(json['user_name']),
        userEmail: _s(json['user_email']),
        amount: _i(json['amount']),
        status: _s(json['status']),
        note: _s(json['note']),
        packageName: _s(json['package_name']),
        rejectionReason: _s(json['rejection_reason']),
      );

  String get statusLabel => switch (status) {
    'pending' => 'Menunggu verifikasi',
    'approved' => 'Disetujui',
    'rejected' => 'Ditolak',
    'cancelled' => 'Dibatalkan',
    _ => status,
  };
}

class SchoolSubscriptionRow {
  const SchoolSubscriptionRow({
    required this.schoolId,
    required this.schoolName,
    required this.status,
    required this.configured,
    required this.planName,
    required this.studentLimit,
    required this.teacherLimit,
    required this.students,
    required this.teachers,
    this.expiresAt,
  });

  final String schoolId;
  final String schoolName;
  final String status;
  final bool configured;
  final String planName;
  final int studentLimit;
  final int teacherLimit;
  final int students;
  final int teachers;
  final DateTime? expiresAt;

  factory SchoolSubscriptionRow.fromJson(Map<String, dynamic> json) =>
      SchoolSubscriptionRow(
        schoolId: _s(json['school_id']),
        schoolName: _s(json['school_name']),
        status: _s(json['status']),
        configured: json['configured'] == true,
        planName: _s(json['plan_name']),
        studentLimit: _i(json['student_limit']),
        teacherLimit: _i(json['teacher_limit']),
        students: _i(json['students']),
        teachers: _i(json['teachers']),
        expiresAt: json['expires_at'] == null
            ? null
            : DateTime.tryParse(_s(json['expires_at'])),
      );
}

class PlatformAdminRepository {
  const PlatformAdminRepository(this._api);
  final ApiClient _api;

  Future<PlatformOverview> dashboard() async {
    final data = await _api.get('/admin/dashboard');
    return PlatformOverview.fromJson(
      (data['overview'] as Map<String, dynamic>?) ?? const {},
    );
  }

  Future<List<TeacherVerificationRow>> teacherVerifications(
    String status,
  ) async {
    final data = await _api.get(
      '/admin/teachers/verification',
      query: {if (status.isNotEmpty) 'status': status, 'per_page': 50},
    );
    return _list(data['items'])
        .map((e) => TeacherVerificationRow.fromJson(e as Map<String, dynamic>))
        .toList(growable: false);
  }

  Future<void> approveTeacher(String id) =>
      _api.post('/admin/teachers/$id/verify', const <String, dynamic>{});

  Future<void> rejectTeacher(String id, String reason) =>
      _api.post('/admin/teachers/$id/reject', {'reason': reason});

  Future<List<CBTAdminPayment>> cbtPayments(String status) async {
    final data = await _api.get(
      '/admin/cbt-payments',
      query: {if (status.isNotEmpty) 'status': status, 'per_page': 50},
    );
    return _list(data['items'])
        .map((e) => CBTAdminPayment.fromJson(e as Map<String, dynamic>))
        .toList(growable: false);
  }

  Future<void> approveCBTPayment(String id) =>
      _api.post('/admin/cbt-payments/$id/approve', const <String, dynamic>{});

  Future<void> rejectCBTPayment(String id, String reason) =>
      _api.post('/admin/cbt-payments/$id/reject', {'reason': reason});

  Future<List<SchoolSubscriptionRow>> subscriptions() async {
    final data = await _api.get('/admin/school-subscriptions');
    return _list(data['subscriptions'])
        .map((e) => SchoolSubscriptionRow.fromJson(e as Map<String, dynamic>))
        .toList(growable: false);
  }

  Future<void> setSubscription(
    String schoolId, {
    required String planName,
    required int studentLimit,
    required int teacherLimit,
    required DateTime expiresAt,
  }) => _api.put('/admin/school-subscriptions/$schoolId', {
    'plan_name': planName,
    'student_limit': studentLimit,
    'teacher_limit': teacherLimit,
    'expires_at': expiresAt.toUtc().toIso8601String(),
  });

  Future<void> setSchoolStatus(String schoolId, String status) =>
      _api.patch('/admin/schools/$schoolId/status', {'status': status});
}

final platformAdminRepositoryProvider = Provider<PlatformAdminRepository>(
  (ref) => PlatformAdminRepository(ref.watch(apiClientProvider)),
);
