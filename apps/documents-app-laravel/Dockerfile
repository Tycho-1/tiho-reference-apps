FROM composer:2 AS composer

FROM php:8.6-cli-bookworm AS vendor

COPY --from=composer /usr/bin/composer /usr/bin/composer

RUN apt-get update \
    && apt-get install -y --no-install-recommends git unzip libonig-dev libzip-dev \
    && docker-php-ext-install -j"$(nproc)" mbstring zip \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY composer.json composer.lock ./

RUN composer install \
    --no-dev \
    --no-interaction \
    --no-scripts \
    --prefer-dist \
    --no-autoloader

COPY . .

RUN composer dump-autoload --optimize --no-dev --no-scripts \
    && mkdir -p \
        storage/app/public \
        storage/framework/cache/data \
        storage/framework/sessions \
        storage/framework/views \
        storage/logs \
        bootstrap/cache \
    && chmod -R a+rX /app

FROM php:8.6-fpm-bookworm

# The base image can lag behind Debian security updates. The scan fails on a fixable HIGH.
RUN apt-get update \
    && apt-get upgrade -y --no-install-recommends \
    && apt-get install -y --no-install-recommends libpq-dev libonig-dev unzip libtool \
        ${PHPIZE_DEPS} \
    && docker-php-ext-install -j"$(nproc)" mbstring pdo_pgsql \
    && rm -rf /var/lib/apt/lists/*

RUN --mount=type=bind,from=ghcr.io/php/pie:1.6.4-bin,source=/pie,target=/usr/local/bin/pie \
    pie install --no-cache phpredis/phpredis:6.4.0 \
    && apt-get purge -y --auto-remove ${PHPIZE_DEPS} unzip libtool \
    && rm -rf /root/.pie /root/.composer /tmp/pear

COPY docker/php-fpm.conf /usr/local/etc/php-fpm.conf
COPY docker/php.ini /usr/local/etc/php/conf.d/zz-documents-app-laravel.ini

WORKDIR /var/www/html

COPY --from=vendor /app /var/www/html

# The code stays owned by root, so PHP-FPM cannot change it. Only these paths are writable.
RUN chown -R 33:33 storage bootstrap/cache

USER 33:33

EXPOSE 9000

ENTRYPOINT ["php-fpm"]
CMD ["--nodaemonize", "--force-stderr"]
