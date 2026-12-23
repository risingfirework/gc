import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../core/network/api_client.dart';
import '../common/async_ui.dart';

class AppNotification {
  const AppNotification({
    required this.id,
    required this.title,
    required this.body,
    required this.createdAt,
    this.link,
    this.read = false,
  });

  final String id;
  final String title;
  final String body;
  final DateTime createdAt;
  final String? link;
  final bool read;

  factory AppNotification.fromJson(Map<String, dynamic> json) {
    final rawLink = (json['link'] as String?)?.trim();
    return AppNotification(
      id: json['id']?.toString() ?? '',
      title: json['title']?.toString() ?? '',
      body: json['body']?.toString() ?? '',
      createdAt:
          DateTime.tryParse(json['created_at']?.toString() ?? '') ??
          DateTime.fromMillisecondsSinceEpoch(0),
      link: (rawLink == null || rawLink.isEmpty) ? null : rawLink,
      read: json['read_at'] != null,
    );
  }
}

class NotificationRepository {
  const NotificationRepository(this._api);
  final ApiClient _api;

  Future<List<AppNotification>> list() async {
    final data = await _api.get('/notifications');
    final items = data['notifications'];
    return (items is List ? items : const [])
        .map((item) => AppNotification.fromJson(item as Map<String, dynamic>))
        .toList(growable: false);
  }

  Future<int> unreadCount() async {
    final data = await _api.get('/notifications/unread-count');
    return (data['unread_count'] as num?)?.toInt() ?? 0;
  }

  Future<void> markRead(String id) => _api.patch('/notifications/$id/read', {});

  Future<void> markAllRead() => _api.patch('/notifications/mark-all-read', {});
}

final notificationRepositoryProvider = Provider<NotificationRepository>(
  (ref) => NotificationRepository(ref.watch(apiClientProvider)),
);

/// Pusat notifikasi untuk seluruh peran (parity lonceng notifikasi web).
class NotificationsScreen extends ConsumerStatefulWidget {
  const NotificationsScreen({super.key, this.repository, this.onReadChanged});

  /// Opsional agar mudah diuji; bila null memakai provider global.
  final NotificationRepository? repository;

  /// Dipanggil dengan jumlah belum dibaca setiap kali status baca berubah.
  final void Function(int unread)? onReadChanged;

  @override
  ConsumerState<NotificationsScreen> createState() =>
      _NotificationsScreenState();
}

class _NotificationsScreenState extends ConsumerState<NotificationsScreen> {
  LoadState<List<AppNotification>> _state = const LoadState(loading: true);

  NotificationRepository get _repo =>
      widget.repository ?? ref.read(notificationRepositoryProvider);

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() => _state = LoadState(data: _state.data, loading: true));
    try {
      final items = await _repo.list();
      if (!mounted) return;
      setState(() => _state = LoadState.value(items));
    } on Object catch (error) {
      if (!mounted) return;
      setState(() => _state = LoadState.failure(apiMessage(error)));
    }
  }

  Future<void> _open(AppNotification item) async {
    if (!item.read) {
      try {
        await _repo.markRead(item.id);
      } on Object {
        // Status baca bersifat best-effort; tetap tandai di layar.
      }
    }
    if (!mounted) return;
    setState(() {
      _state = LoadState.value([
        for (final n in _state.data ?? const <AppNotification>[])
          if (n.id == item.id)
            AppNotification(
              id: n.id,
              title: n.title,
              body: n.body,
              createdAt: n.createdAt,
              link: n.link,
              read: true,
            )
          else
            n,
      ]);
    });
    widget.onReadChanged?.call(
      (_state.data ?? const <AppNotification>[]).where((n) => !n.read).length,
    );
    final link = item.link;
    if (link == null) return;
    final uri = Uri.tryParse(link);
    if (uri == null ||
        !uri.hasAuthority ||
        !['http', 'https'].contains(uri.scheme)) {
      return;
    }
    try {
      await launchUrl(uri, mode: LaunchMode.externalApplication);
    } on Exception {
      if (mounted) notify(context, 'Tautan tidak dapat dibuka.');
    }
  }

  Future<void> _markAllRead() async {
    try {
      await _repo.markAllRead();
      if (!mounted) return;
      await _load();
    } on Object catch (error) {
      if (mounted) notify(context, apiMessage(error));
    }
  }

  String _relative(DateTime value) {
    final diff = DateTime.now().difference(value);
    if (diff.inMinutes < 1) return 'baru saja';
    if (diff.inMinutes < 60) return '${diff.inMinutes} menit lalu';
    if (diff.inHours < 24) return '${diff.inHours} jam lalu';
    return '${diff.inDays} hari lalu';
  }

  @override
  Widget build(BuildContext context) {
    final unread = (_state.data ?? const <AppNotification>[])
        .where((item) => !item.read)
        .length;
    return Scaffold(
      appBar: AppBar(
        title: const Text('Notifikasi'),
        actions: [
          if (unread > 0)
            TextButton(
              onPressed: _markAllRead,
              child: const Text('Tandai semua dibaca'),
            ),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: _load,
        child: AsyncBody<List<AppNotification>>(
          state: _state,
          retry: _load,
          emptyLabel: 'Belum ada notifikasi.',
          builder: (items) => ListView.builder(
            physics: const AlwaysScrollableScrollPhysics(),
            padding: const EdgeInsets.all(12),
            itemCount: items.length,
            itemBuilder: (context, index) {
              final item = items[index];
              return Card(
                margin: const EdgeInsets.only(bottom: 8),
                child: ListTile(
                  leading: Icon(
                    item.read
                        ? Icons.notifications_none
                        : Icons.notifications_active,
                    color: item.read ? null : Colors.orangeAccent,
                  ),
                  title: Text(item.title),
                  subtitle: Text('${item.body}\n${_relative(item.createdAt)}'),
                  isThreeLine: true,
                  onTap: () => _open(item),
                ),
              );
            },
          ),
        ),
      ),
    );
  }
}
