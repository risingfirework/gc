import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../core/network/api_client.dart';
import '../common/file_share.dart';
import 'student_repository.dart';

class StudentRankingScreen extends ConsumerStatefulWidget {
  const StudentRankingScreen({super.key});
  @override
  ConsumerState<StudentRankingScreen> createState() =>
      _StudentRankingScreenState();
}

class _StudentRankingScreenState extends ConsumerState<StudentRankingScreen> {
  String level = '';
  String mode = 'score';
  late Future<List<StudentRanking>> ranking;

  @override
  void initState() {
    super.initState();
    _reload();
  }

  void _reload() {
    ranking = StudentRepository(
      ref.read(apiClientProvider),
    ).ranking(level, mode);
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Ranking Global')),
    body: Column(
      children: [
        Padding(
          padding: const EdgeInsets.all(16),
          child: Row(
            children: [
              Expanded(
                child: DropdownButtonFormField<String>(
                  initialValue: level,
                  decoration: const InputDecoration(labelText: 'Jenjang'),
                  items: const [
                    DropdownMenuItem(value: '', child: Text('Semua')),
                    DropdownMenuItem(value: 'SD', child: Text('SD')),
                    DropdownMenuItem(value: 'SMP', child: Text('SMP')),
                    DropdownMenuItem(value: 'SMA', child: Text('SMA')),
                    DropdownMenuItem(value: 'SMK', child: Text('SMK')),
                  ],
                  onChanged: (value) => setState(() {
                    level = value!;
                    _reload();
                  }),
                ),
              ),
              const SizedBox(width: 12),
              Expanded(
                child: DropdownButtonFormField<String>(
                  initialValue: mode,
                  decoration: const InputDecoration(labelText: 'Urutkan'),
                  items: const [
                    DropdownMenuItem(value: 'score', child: Text('Nilai')),
                    DropdownMenuItem(
                      value: 'activity',
                      child: Text('Aktivitas'),
                    ),
                  ],
                  onChanged: (value) => setState(() {
                    mode = value!;
                    _reload();
                  }),
                ),
              ),
            ],
          ),
        ),
        Expanded(
          child: FutureBuilder<List<StudentRanking>>(
            future: ranking,
            builder: (context, snapshot) {
              if (snapshot.connectionState != ConnectionState.done) {
                return const Center(child: CircularProgressIndicator());
              }
              if (snapshot.hasError) {
                return _LoadError(
                  message: 'Ranking gagal dimuat: ${snapshot.error}',
                  retry: () => setState(_reload),
                );
              }
              final items = snapshot.requireData;
              if (items.isEmpty) {
                return const Center(child: Text('Belum ada peringkat.'));
              }
              return ListView.builder(
                itemCount: items.length,
                itemBuilder: (context, index) {
                  final item = items[index];
                  return ListTile(
                    leading: CircleAvatar(child: Text('${item.rank}')),
                    title: Text(
                      item.isCurrentUser ? '${item.name} (Anda)' : item.name,
                    ),
                    subtitle: Text(
                      '${item.level} · ${item.examsDone} ujian · '
                      '${item.percentile.toStringAsFixed(1)} persentil',
                    ),
                  );
                },
              );
            },
          ),
        ),
      ],
    ),
  );
}

class StudentOrdersScreen extends ConsumerStatefulWidget {
  const StudentOrdersScreen({super.key});
  @override
  ConsumerState<StudentOrdersScreen> createState() =>
      _StudentOrdersScreenState();
}

class _StudentOrdersScreenState extends ConsumerState<StudentOrdersScreen>
    with WidgetsBindingObserver {
  late Future<List<StudentOrder>> orders;
  Timer? clock;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    _reload();
    clock = Timer.periodic(const Duration(seconds: 1), (_) {
      if (mounted) setState(() {});
    });
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    clock?.cancel();
    super.dispose();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed && mounted) setState(_reload);
  }

  void _reload() {
    orders = StudentRepository(ref.read(apiClientProvider)).orders();
  }

  Future<void> _pay(StudentOrder order) async {
    if (!order.canPay(DateTime.now())) {
      setState(() {});
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('Batas waktu pembayaran sudah berakhir.')),
      );
      return;
    }
    final uri = Uri.tryParse(order.paymentUrl!);
    if (uri == null ||
        !uri.hasAuthority ||
        !['http', 'https'].contains(uri.scheme)) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('Tautan pembayaran tidak valid.')),
      );
      return;
    }
    try {
      final opened = await launchUrl(uri, mode: LaunchMode.externalApplication);
      if (!opened && mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(
            content: Text('Halaman pembayaran tidak dapat dibuka.'),
          ),
        );
      }
    } on Exception catch (error) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('Pembayaran gagal dibuka: $error')),
        );
      }
    }
  }

  Future<void> _downloadInvoice(StudentOrder order) async {
    final error = await downloadAndSharePdf(
      ref.read(apiClientProvider),
      '/transactions/${order.id}/invoice.pdf',
      'faktur-${order.invoice}',
    );
    if (!mounted) return;
    if (error != null) {
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text(error)));
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(
      title: const Text('Pesanan'),
      actions: [
        IconButton(
          tooltip: 'Muat ulang',
          onPressed: () => setState(_reload),
          icon: const Icon(Icons.refresh),
        ),
      ],
    ),
    body: FutureBuilder<List<StudentOrder>>(
      future: orders,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done) {
          return const Center(child: CircularProgressIndicator());
        }
        if (snapshot.hasError) {
          return _LoadError(
            message: 'Pesanan gagal dimuat: ${snapshot.error}',
            retry: () => setState(_reload),
          );
        }
        final items = snapshot.requireData;
        if (items.isEmpty) {
          return const Center(child: Text('Belum ada pesanan.'));
        }
        final now = DateTime.now();
        return ListView.builder(
          padding: const EdgeInsets.all(16),
          itemCount: items.length,
          itemBuilder: (context, index) {
            final item = items[index];
            final status = item.isExpired(now) ? 'expired' : item.status;
            final label =
                const {
                  'pending': 'Menunggu pembayaran',
                  'paid': 'Lunas',
                  'failed': 'Gagal',
                  'expired': 'Kedaluwarsa',
                  'refund_pending': 'Refund diproses',
                  'refunded': 'Direfund',
                }[status] ??
                status;
            return Card(
              child: ListTile(
                title: Text(item.title),
                subtitle: Text(
                  '${item.invoice}\nRp ${item.amount.toStringAsFixed(0)} · $label',
                ),
                isThreeLine: true,
                trailing: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    if (item.id.isNotEmpty && item.status == 'paid')
                      IconButton(
                        tooltip: 'Unduh faktur',
                        icon: const Icon(Icons.picture_as_pdf_outlined),
                        onPressed: () => _downloadInvoice(item),
                      ),
                    if (item.canPay(now))
                      TextButton(
                        onPressed: () => _pay(item),
                        child: const Text('Bayar'),
                      ),
                  ],
                ),
              ),
            );
          },
        );
      },
    ),
  );
}

class StudentVideosScreen extends ConsumerStatefulWidget {
  const StudentVideosScreen({super.key});
  @override
  ConsumerState<StudentVideosScreen> createState() =>
      _StudentVideosScreenState();
}

class _StudentVideosScreenState extends ConsumerState<StudentVideosScreen> {
  late Future<List<StudentVideo>> videos;

  @override
  void initState() {
    super.initState();
    _reload();
  }

  void _reload() {
    videos = StudentRepository(ref.read(apiClientProvider)).videos();
  }

  Future<void> _openVideo(StudentVideo video) async {
    final input = video.url.trim();
    const hosts = {
      'youtube.com',
      'www.youtube.com',
      'm.youtube.com',
      'youtube-nocookie.com',
      'www.youtube-nocookie.com',
      'youtu.be',
    };
    final parsed = Uri.tryParse(input);
    String? id;
    if (RegExp(r'^[\w-]{6,15}$').hasMatch(input)) {
      id = input;
    } else if (parsed != null &&
        ['http', 'https'].contains(parsed.scheme) &&
        hosts.contains(parsed.host)) {
      if (parsed.host == 'youtu.be' && parsed.pathSegments.isNotEmpty) {
        id = parsed.pathSegments.first;
      } else if (parsed.path == '/watch') {
        id = parsed.queryParameters['v'];
      } else if (parsed.pathSegments.length >= 2 &&
          ['embed', 'shorts', 'live'].contains(parsed.pathSegments.first)) {
        id = parsed.pathSegments[1];
      }
    }
    if (id == null || !RegExp(r'^[\w-]{6,15}$').hasMatch(id)) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('Tautan video YouTube tidak valid.')),
      );
      return;
    }
    final uri = Uri.https('www.youtube.com', '/watch', {'v': id});
    try {
      final opened = await launchUrl(uri, mode: LaunchMode.externalApplication);
      if (!opened && mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(content: Text('Video tidak dapat dibuka.')),
        );
      }
    } on Exception catch (error) {
      if (mounted) {
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(SnackBar(content: Text('Video gagal dibuka: $error')));
      }
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Video')),
    body: FutureBuilder<List<StudentVideo>>(
      future: videos,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done) {
          return const Center(child: CircularProgressIndicator());
        }
        if (snapshot.hasError) {
          return _LoadError(
            message: 'Video gagal dimuat: ${snapshot.error}',
            retry: () => setState(_reload),
          );
        }
        final items = snapshot.requireData;
        if (items.isEmpty) {
          return const Center(child: Text('Belum ada video.'));
        }
        return ListView(
          padding: const EdgeInsets.all(16),
          children: [
            for (final item in items)
              Card(
                child: ListTile(
                  leading: const Icon(Icons.play_circle_outline),
                  title: Text(item.title.isEmpty ? 'Putar video' : item.title),
                  onTap: () => _openVideo(item),
                ),
              ),
          ],
        );
      },
    ),
  );
}

class StudentTestimonialScreen extends ConsumerStatefulWidget {
  const StudentTestimonialScreen({super.key});
  @override
  ConsumerState<StudentTestimonialScreen> createState() =>
      _StudentTestimonialScreenState();
}

class _StudentTestimonialScreenState
    extends ConsumerState<StudentTestimonialScreen> {
  final quote = TextEditingController();
  late Future<Map<String, dynamic>?> testimonial;
  bool saving = false;

  @override
  void initState() {
    super.initState();
    _reload();
  }

  void _reload() {
    testimonial = StudentRepository(ref.read(apiClientProvider)).testimonial();
  }

  @override
  void dispose() {
    quote.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    final value = quote.text.trim();
    if (saving) return;
    if (value.isEmpty) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('Tulis testimoni terlebih dahulu.')),
      );
      return;
    }
    setState(() => saving = true);
    try {
      final item = await StudentRepository(
        ref.read(apiClientProvider),
      ).submitTestimonial(value);
      if (mounted) {
        setState(() {
          testimonial = Future.value(item);
        });
      }
    } on ApiFailure catch (error) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('Testimoni gagal dikirim: ${error.message}')),
        );
      }
    } finally {
      if (mounted) setState(() => saving = false);
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Testimoni')),
    body: FutureBuilder<Map<String, dynamic>?>(
      future: testimonial,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done) {
          return const Center(child: CircularProgressIndicator());
        }
        if (snapshot.hasError) {
          return _LoadError(
            message: 'Testimoni gagal dimuat: ${snapshot.error}',
            retry: () => setState(_reload),
          );
        }
        final item = snapshot.data;
        return ListView(
          padding: const EdgeInsets.all(20),
          children: [
            if (item != null) ...[
              const Text('Testimoni Anda sudah diterima.'),
              const SizedBox(height: 12),
              Text(item['quote'] as String),
              const SizedBox(height: 8),
              Text('Status: ${item['status']}'),
            ] else ...[
              const Text('Ceritakan pengalaman belajar Anda.'),
              TextField(
                controller: quote,
                maxLines: 5,
                decoration: const InputDecoration(labelText: 'Testimoni'),
              ),
              const SizedBox(height: 16),
              FilledButton(
                onPressed: saving ? null : _submit,
                child: Text(saving ? 'Mengirim...' : 'Kirim testimoni'),
              ),
            ],
          ],
        );
      },
    ),
  );
}

class StudentProfileEditScreen extends ConsumerStatefulWidget {
  const StudentProfileEditScreen({super.key, required this.user});
  final Map<String, dynamic> user;

  @override
  ConsumerState<StudentProfileEditScreen> createState() =>
      _StudentProfileEditScreenState();
}

class _StudentProfileEditScreenState
    extends ConsumerState<StudentProfileEditScreen> {
  late final TextEditingController name;
  late final TextEditingController phone;
  late final TextEditingController birthDate;
  late String level;
  bool saving = false;

  @override
  void initState() {
    super.initState();
    name = TextEditingController(text: widget.user['name'] as String);
    phone = TextEditingController(text: widget.user['phone'] as String);
    birthDate = TextEditingController(
      text: widget.user['birth_date'] as String,
    );
    level = widget.user['school_level'] as String;
  }

  @override
  void dispose() {
    name.dispose();
    phone.dispose();
    birthDate.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    if (saving) return;
    setState(() => saving = true);
    try {
      await StudentRepository(ref.read(apiClientProvider)).updateProfile({
        'name': name.text.trim(),
        'phone': phone.text.trim(),
        'birth_date': birthDate.text.trim(),
        if (level != widget.user['school_level']) 'school_level': level,
      });
      if (mounted) Navigator.pop(context, true);
    } on ApiFailure catch (error) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('Profil gagal disimpan: ${error.message}')),
        );
      }
    } finally {
      if (mounted) setState(() => saving = false);
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Ubah profil')),
    body: ListView(
      padding: const EdgeInsets.all(20),
      children: [
        TextField(
          controller: name,
          maxLength: 120,
          decoration: const InputDecoration(labelText: 'Nama lengkap'),
        ),
        TextField(
          controller: phone,
          maxLength: 20,
          keyboardType: TextInputType.phone,
          decoration: const InputDecoration(labelText: 'Nomor telepon'),
        ),
        TextField(
          controller: birthDate,
          keyboardType: TextInputType.datetime,
          decoration: const InputDecoration(
            labelText: 'Tanggal lahir',
            hintText: 'YYYY-MM-DD',
          ),
        ),
        DropdownButtonFormField<String>(
          initialValue: level,
          decoration: const InputDecoration(labelText: 'Jenjang'),
          items: [
            for (final item in [
              'SD',
              'SMP',
              'SMA',
              if (widget.user['school_level'] == 'SMK') 'SMK',
            ])
              DropdownMenuItem(value: item, child: Text(item)),
          ],
          onChanged: saving ? null : (value) => setState(() => level = value!),
        ),
        const SizedBox(height: 20),
        FilledButton(
          onPressed: saving ? null : _save,
          child: Text(saving ? 'Menyimpan...' : 'Simpan profil'),
        ),
      ],
    ),
  );
}

class _LoadError extends StatelessWidget {
  const _LoadError({required this.message, required this.retry});
  final String message;
  final VoidCallback retry;

  @override
  Widget build(BuildContext context) => Center(
    child: Padding(
      padding: const EdgeInsets.all(20),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          Text(message, textAlign: TextAlign.center),
          TextButton(onPressed: retry, child: const Text('Coba lagi')),
        ],
      ),
    ),
  );
}
