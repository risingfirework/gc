import '../../core/network/api_client.dart';

class StudentExam {
  const StudentExam({
    required this.id,
    required this.title,
    required this.examType,
    required this.durationMinutes,
    required this.totalQuestions,
    required this.submitted,
    required this.scoreReleased,
    required this.reviewAvailable,
    this.userExamId,
    this.score,
  });

  final String id;
  final String title;
  final String examType;
  final int durationMinutes;
  final int totalQuestions;
  final bool submitted;
  final bool scoreReleased;
  final bool reviewAvailable;
  final String? userExamId;
  final double? score;

  factory StudentExam.fromPackage(Map<String, dynamic> json) => StudentExam(
    id: json['id'] as String,
    title: json['title'] as String,
    examType: json['exam_type'] as String,
    durationMinutes: (json['duration_minutes'] as num).toInt(),
    totalQuestions: (json['total_questions'] as num).toInt(),
    submitted: json['user_exam_id'] != null,
    scoreReleased: json['score_released'] as bool? ?? false,
    reviewAvailable: json['review_available'] as bool? ?? false,
    userExamId: json['user_exam_id'] as String?,
    score: (json['total_score'] as num?)?.toDouble(),
  );

  factory StudentExam.fromLookup(Map<String, dynamic> json) => StudentExam(
    id: json['exam_id'] as String,
    title: json['title'] as String,
    examType: 'cbt',
    durationMinutes: (json['duration_minutes'] as num).toInt(),
    totalQuestions: (json['total_questions'] as num).toInt(),
    submitted: json['submitted'] as bool,
    scoreReleased: json['score_released'] as bool? ?? false,
    reviewAvailable: json['review_available'] as bool? ?? false,
    userExamId: json['user_exam_id'] as String?,
  );
}

class StudentPackage {
  const StudentPackage({required this.id, required this.title});
  final String id;
  final String title;

  factory StudentPackage.fromJson(Map<String, dynamic> json) =>
      StudentPackage(id: json['id'] as String, title: json['title'] as String);
}

class CBTLookupPackage {
  const CBTLookupPackage({required this.title, required this.exams});
  final String title;
  final List<StudentExam> exams;

  factory CBTLookupPackage.fromJson(Map<String, dynamic> json) =>
      CBTLookupPackage(
        title: json['title'] as String,
        exams: (json['exams'] as List<dynamic>)
            .map((item) => StudentExam.fromLookup(item as Map<String, dynamic>))
            .toList(growable: false),
      );
}

class StudentRanking {
  const StudentRanking({
    required this.rank,
    required this.name,
    required this.level,
    required this.percentile,
    required this.examsDone,
    required this.isCurrentUser,
  });
  final int rank;
  final String name;
  final String level;
  final double percentile;
  final int examsDone;
  final bool isCurrentUser;

  factory StudentRanking.fromJson(Map<String, dynamic> json) => StudentRanking(
    rank: (json['rank'] as num).toInt(),
    name: json['display_name'] as String,
    level: json['school_level'] as String,
    percentile: (json['best_percentile'] as num).toDouble(),
    examsDone: (json['exams_done'] as num).toInt(),
    isCurrentUser: json['is_current_user'] as bool,
  );
}

class StudentOrder {
  const StudentOrder({
    required this.invoice,
    required this.title,
    required this.amount,
    required this.status,
    this.id = '',
    this.paymentUrl,
    this.expiresAt,
  });
  final String id;
  final String invoice;
  final String title;
  final double amount;
  final String status;
  final String? paymentUrl;
  final DateTime? expiresAt;

  factory StudentOrder.fromJson(Map<String, dynamic> json) => StudentOrder(
    id: json['id']?.toString() ?? '',
    invoice: json['invoice_number'] as String,
    title: json['package_title'] as String,
    amount: (json['amount'] as num).toDouble(),
    status: json['status'] as String,
    paymentUrl: json['payment_url'] as String?,
    expiresAt: json['expires_at'] == null
        ? null
        : DateTime.parse(json['expires_at'] as String),
  );

  bool isExpired(DateTime now) =>
      status == 'pending' && expiresAt != null && !expiresAt!.isAfter(now);
  bool canPay(DateTime now) =>
      status == 'pending' &&
      !isExpired(now) &&
      (paymentUrl?.isNotEmpty ?? false);
}

class StudentVideo {
  const StudentVideo({required this.title, required this.url});
  final String title;
  final String url;
  factory StudentVideo.fromJson(Map<String, dynamic> json) =>
      StudentVideo(title: json['title'] as String, url: json['url'] as String);
}

class StudentRepository {
  const StudentRepository(this._api);
  final ApiClient _api;

  Future<Map<String, dynamic>> currentUser() async =>
      (await _api.get('/auth/me'))['user'] as Map<String, dynamic>;

  Future<Map<String, dynamic>> updateProfile(
    Map<String, dynamic> input,
  ) async =>
      (await _api.patch('/auth/me', input))['user'] as Map<String, dynamic>;

  Future<List<StudentRanking>> ranking(String level, String mode) async =>
      ((await _api.get(
                '/rankings/global',
                query: {
                  'page': 1,
                  'per_page': 50,
                  if (level.isNotEmpty) 'jenjang': level,
                  if (mode == 'activity') 'mode': mode,
                },
              ))['items']
              as List<dynamic>)
          .map((item) => StudentRanking.fromJson(item as Map<String, dynamic>))
          .toList(growable: false);

  Future<List<StudentOrder>> orders() async =>
      ((await _api.get('/transactions/mine'))['data'] as List<dynamic>)
          .map((item) => StudentOrder.fromJson(item as Map<String, dynamic>))
          .toList(growable: false);

  Future<List<StudentVideo>> videos() async {
    final settings =
        (await _api.get('/settings'))['settings'] as Map<String, dynamic>;
    return (settings['youtube_videos'] as List<dynamic>)
        .map((item) => StudentVideo.fromJson(item as Map<String, dynamic>))
        .toList(growable: false);
  }

  Future<Map<String, dynamic>?> testimonial() async =>
      (await _api.get('/testimonials/mine'))['testimonial']
          as Map<String, dynamic>?;

  Future<Map<String, dynamic>> submitTestimonial(String quote) async =>
      (await _api.post('/testimonials', {'quote': quote}))['testimonial']
          as Map<String, dynamic>;

  Future<List<StudentPackage>> ownedPackages() async =>
      ((await _api.get('/packages/mine'))['data'] as List<dynamic>)
          .map((item) => StudentPackage.fromJson(item as Map<String, dynamic>))
          .toList(growable: false);

  Future<List<StudentExam>> packageExams(String packageId) async =>
      ((await _api.get('/packages/$packageId/exams'))['data'] as List<dynamic>)
          .map((item) => StudentExam.fromPackage(item as Map<String, dynamic>))
          .toList(growable: false);

  Future<List<CBTLookupPackage>> lookupCBT(String token) async =>
      ((await _api.get('/cbt/lookup', headers: {'X-CBT-Token': token}))['data']
              as List<dynamic>)
          .map(
            (item) => CBTLookupPackage.fromJson(item as Map<String, dynamic>),
          )
          .toList(growable: false);
}
