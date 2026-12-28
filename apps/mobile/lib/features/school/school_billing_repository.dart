import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/network/api_client.dart';

String _asString(dynamic value) => value?.toString() ?? '';
int _asInt(dynamic value) =>
    value is num ? value.toInt() : int.tryParse(_asString(value)) ?? 0;
bool _asBool(dynamic value) =>
    value == true || _asString(value).toLowerCase() == 'true';
List<dynamic> _asList(dynamic value) => value is List ? value : const [];

/// Paket langganan sekolah yang dapat dibeli operator.
class SchoolPackage {
  const SchoolPackage({
    required this.id,
    required this.name,
    required this.description,
    required this.priceAmount,
    required this.currency,
    required this.validityDays,
    required this.studentLimit,
    required this.teacherLimit,
    required this.active,
    required this.sortOrder,
  });

  final String id;
  final String name;
  final String description;
  final int priceAmount;
  final String currency;
  final int validityDays;
  final int studentLimit;
  final int teacherLimit;
  final bool active;
  final int sortOrder;

  factory SchoolPackage.fromJson(Map<String, dynamic> json) => SchoolPackage(
    id: _asString(json['id']),
    name: _asString(json['name']),
    description: _asString(json['description']),
    priceAmount: _asInt(json['price_amount']),
    currency: _asString(json['currency']),
    validityDays: _asInt(json['validity_days']),
    studentLimit: _asInt(json['student_limit']),
    teacherLimit: _asInt(json['teacher_limit']),
    active: _asBool(json['active']),
    sortOrder: _asInt(json['sort_order']),
  );
}

/// Status langganan sekolah saat ini.
class SchoolBillingStatus {
  const SchoolBillingStatus({
    required this.schoolId,
    required this.schoolStatus,
    required this.planName,
    required this.studentLimit,
    required this.teacherLimit,
    required this.expiresAt,
    required this.students,
    required this.teachers,
    required this.active,
  });

  final String schoolId;
  final String schoolStatus;
  final String planName;
  final int studentLimit;
  final int teacherLimit;
  final String expiresAt;
  final int students;
  final int teachers;
  final bool active;

  factory SchoolBillingStatus.fromJson(Map<String, dynamic> json) =>
      SchoolBillingStatus(
        schoolId: _asString(json['school_id']),
        schoolStatus: _asString(json['school_status']),
        planName: _asString(json['plan_name']),
        studentLimit: _asInt(json['student_limit']),
        teacherLimit: _asInt(json['teacher_limit']),
        expiresAt: _asString(json['expires_at']),
        students: _asInt(json['students']),
        teachers: _asInt(json['teachers']),
        active: _asBool(json['active']),
      );
}

/// Pesanan/langganan sekolah (invoice).
class SchoolBillingOrder {
  const SchoolBillingOrder({
    required this.id,
    required this.packageName,
    required this.invoiceNumber,
    required this.amount,
    required this.currency,
    required this.validityDays,
    required this.status,
    required this.paymentUrl,
    required this.expiresAt,
    required this.paidAt,
    required this.periodStart,
    required this.periodEnd,
    required this.createdAt,
  });

  final String id;
  final String packageName;
  final String invoiceNumber;
  final int amount;
  final String currency;
  final int validityDays;
  final String status;
  final String paymentUrl;
  final String expiresAt;
  final String paidAt;
  final String periodStart;
  final String periodEnd;
  final String createdAt;

  bool get isPaid => status == 'paid';
  bool get canPay => !isPaid && paymentUrl.isNotEmpty && expiresAt.isNotEmpty;

  factory SchoolBillingOrder.fromJson(Map<String, dynamic> json) =>
      SchoolBillingOrder(
        id: _asString(json['id']),
        packageName: _asString(json['package_name']),
        invoiceNumber: _asString(json['invoice_number']),
        amount: _asInt(json['amount']),
        currency: _asString(json['currency']),
        validityDays: _asInt(json['validity_days']),
        status: _asString(json['status']),
        paymentUrl: _asString(json['payment_url']),
        expiresAt: _asString(json['expires_at']),
        paidAt: _asString(json['paid_at']),
        periodStart: _asString(json['period_start']),
        periodEnd: _asString(json['period_end']),
        createdAt: _asString(json['created_at']),
      );
}

class SchoolBillingRepository {
  SchoolBillingRepository(this._api);
  final ApiClient _api;

  String _base(String schoolId) => '/schools/$schoolId';

  Future<List<SchoolPackage>> packages() async {
    final data = await _api.get('/schools/packages');
    final items = _asList(
      data['packages'],
    ).whereType<Map<String, dynamic>>().map(SchoolPackage.fromJson).toList();
    items.sort((a, b) => a.sortOrder.compareTo(b.sortOrder));
    return items;
  }

  Future<SchoolBillingStatus> status(String schoolId) async {
    final data = await _api.get('${_base(schoolId)}/billing');
    return SchoolBillingStatus.fromJson(data['status'] as Map<String, dynamic>);
  }

  Future<List<SchoolBillingOrder>> orders(String schoolId) async {
    final data = await _api.get('${_base(schoolId)}/billing/orders');
    return _asList(data['orders'])
        .whereType<Map<String, dynamic>>()
        .map(SchoolBillingOrder.fromJson)
        .toList(growable: false);
  }

  Future<SchoolBillingOrder> checkout(String schoolId, String packageId) async {
    final data = await _api.post('${_base(schoolId)}/billing/checkout', {
      'package_id': packageId,
    });
    return SchoolBillingOrder.fromJson(data['order'] as Map<String, dynamic>);
  }
}

final schoolBillingRepositoryProvider = Provider<SchoolBillingRepository>(
  (ref) => SchoolBillingRepository(ref.watch(apiClientProvider)),
);
