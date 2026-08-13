#!/bin/bash
set -e

# auditd не умеет работать под systemd внутри контейнера — запускаем
# демон напрямую. Если ядро хоста не даёт доступ к audit netlink
# (частый случай в managed Docker/CI), auditd упадёт — тогда fallback
# на инструкции в README (auditd на самом хосте Docker или VM вместо контейнера).
if ! /usr/sbin/auditd; then
    echo "WARNING: auditd failed to start — kernel audit subsystem may be unavailable in this container runtime." >&2
    echo "WARNING: exec-tracking via auditd will not work here; consider running this image in a VM instead of plain Docker, or grant --cap-add=AUDIT_CONTROL --cap-add=AUDIT_WRITE." >&2
fi

# держим sshd на переднем плане — это и есть основной процесс контейнера
exec /usr/sbin/sshd -D -e
