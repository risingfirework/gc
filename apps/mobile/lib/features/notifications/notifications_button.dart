import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'notifications_screen.dart';

/// Tombol lonceng notifikasi di AppBar: badge jumlah belum dibaca + buka layar.
class NotificationsButton extends ConsumerStatefulWidget {
  const NotificationsButton({super.key, this.repository});

  final NotificationRepository? repository;

  @override
  ConsumerState<NotificationsButton> createState() =>
      _NotificationsButtonState();
}

class _NotificationsButtonState extends ConsumerState<NotificationsButton> {
  int _unread = 0;

  NotificationRepository get _repo =>
      widget.repository ?? ref.read(notificationRepositoryProvider);

  @override
  void initState() {
    super.initState();
    _refresh();
  }

  Future<void> _refresh() async {
    try {
      final count = await _repo.unreadCount();
      if (mounted) setState(() => _unread = count);
    } on Object {
      // Diam: notifikasi bukan alur kritis.
    }
  }

  Future<void> _open() async {
    await Navigator.push(
      context,
      MaterialPageRoute<void>(
        builder: (_) => NotificationsScreen(
          repository: widget.repository,
          onReadChanged: (value) {
            if (mounted) setState(() => _unread = value);
          },
        ),
      ),
    );
    _refresh();
  }

  @override
  Widget build(BuildContext context) => IconButton(
    tooltip: 'Notifikasi',
    onPressed: _open,
    icon: Badge(
      isLabelVisible: _unread > 0,
      label: Text('$_unread'),
      child: const Icon(Icons.notifications_outlined),
    ),
  );
}
