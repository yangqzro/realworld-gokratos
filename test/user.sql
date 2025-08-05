USE realworld;

DROP Table users;

SHOW CREATE TABLE users;

SHOW CREATE TABLE articles;

SHOW CREATE TABLE article_tags;

CREATE TABLE `users` (
    `id` bigint unsigned NOT NULL AUTO_INCREMENT,
    `created_at` datetime(3) DEFAULT NULL,
    `updated_at` datetime(3) DEFAULT NULL,
    `deleted_at` datetime(3) DEFAULT NULL,
    `username` varchar(50) NOT NULL COMMENT '用户名',
    `email` varchar(100) NOT NULL COMMENT '邮箱',
    `password` varchar(255) NOT NULL COMMENT '密码哈希',
    `bio` varchar(500) DEFAULT NULL COMMENT '个人简介',
    `image` varchar(255) DEFAULT NULL COMMENT '头像URL',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uni_users_username` (`username`),
    UNIQUE KEY `uni_users_email` (`email`),
    KEY `idx_users_deleted_at` (`deleted_at`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci

CREATE TABLE `articles` (
    `id` bigint unsigned NOT NULL AUTO_INCREMENT,
    `created_at` datetime(3) DEFAULT NULL,
    `updated_at` datetime(3) DEFAULT NULL,
    `deleted_at` datetime(3) DEFAULT NULL,
    `slug` varchar(120) NOT NULL COMMENT '文章唯一标识符',
    `title` varchar(120) NOT NULL COMMENT '文章标题',
    `description` varchar(300) DEFAULT NULL COMMENT '文章摘要',
    `body` longtext NOT NULL COMMENT '文章正文内容',
    `author_id` bigint unsigned NOT NULL COMMENT '作者用户ID',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uni_articles_slug` (`slug`),
    KEY `idx_articles_deleted_at` (`deleted_at`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci

CREATE TABLE `article_tags` (
    `article_id` bigint unsigned NOT NULL,
    `tag_id` bigint unsigned NOT NULL,
    PRIMARY KEY (`article_id`, `tag_id`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci

INSERT INTO
    `users` (
        `username`,
        `email`,
        `password`
    )
VALUES (
        'zhangsan',
        'zhangsan@example.com',
        '123456'
    );

UPDATE `users`
SET
    `email` = "zhangsan@example.com"
WHERE
    `username` = "zhangsan";

INSERT INTO
    articles (
        `slug`,
        `title`,
        `description`,
        `body`,
        `author_id`
    )
VALUES (
        "zhangsan-article-2",
        '文章标题',
        '文章描述',
        '文章内容',
        1
    );

INSERT INTO article_tags (`article_id`, `tag_id`) VALUES (1, 1);

INSERT INTO article_tags (`article_id`, `tag_id`) VALUES (1, 2);

DELETE FROM users WHERE id = 1;

SELECT * FROM users;

SELECT * FROM articles;

SELECT * FROM tags;

SELECT * FROM article_tags;

INSERT INTO tags (name) VALUES ("go");

INSERT INTO tags (name) VALUES ("kratos");
