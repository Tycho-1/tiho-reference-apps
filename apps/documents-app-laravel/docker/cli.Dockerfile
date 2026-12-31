FROM composer:2 AS composer

FROM php:8.6-cli-bookworm

COPY --from=composer /usr/bin/composer /usr/bin/composer

RUN apt-get update \
    && apt-get install -y --no-install-recommends git unzip libonig-dev libpq-dev libzip-dev \
    && docker-php-ext-install -j"$(nproc)" mbstring pdo_pgsql zip \
    && rm -rf /var/lib/apt/lists/*
