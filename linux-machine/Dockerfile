# Симуляция целевой Linux-машины: sshd + auditd, чтобы на неё можно было
# развернуть агента ровно так же, как на реальный хост.
FROM ubuntu:22.04

ENV DEBIAN_FRONTEND=noninteractive

RUN apt-get update && apt-get install -y --no-install-recommends \
        openssh-server \
        auditd \
        audispd-plugins \
        sudo \
        curl \
    && rm -rf /var/lib/apt/lists/*

# --- SSH ---
RUN mkdir -p /var/run/sshd

# разрешаем root-логин по паролю — только для тестового стенда, не для прода
RUN sed -i 's/#PermitRootLogin.*/PermitRootLogin yes/' /etc/ssh/sshd_config \
    && sed -i 's/#PasswordAuthentication.*/PasswordAuthentication yes/' /etc/ssh/sshd_config

ARG ROOT_PASSWORD=password
RUN echo "root:${ROOT_PASSWORD}" | chpasswd

# второй, непривилегированный юзер с sudo — чтобы проверить ветку
# "не root, но есть sudo" из CreateScriptHandler
ARG DEPLOY_USER=deploy
ARG DEPLOY_PASSWORD=password
RUN useradd -m -s /bin/bash ${DEPLOY_USER} \
    && echo "${DEPLOY_USER}:${DEPLOY_PASSWORD}" | chpasswd \
    && usermod -aG sudo ${DEPLOY_USER} \
    && echo "${DEPLOY_USER} ALL=(ALL) NOPASSWD:ALL" >> /etc/sudoers.d/deploy \
    && chmod 0440 /etc/sudoers.d/deploy

# --- auditd ---
# auditd в контейнере обычно не может запуститься как systemd-сервис —
# стартуем демон напрямую в foreground-режиме через entrypoint.
RUN mkdir -p /var/log/audit

COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

EXPOSE 22

ENTRYPOINT ["/entrypoint.sh"]
