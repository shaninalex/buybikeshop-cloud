CREATE TABLE catalog.store_brands
(
    id    SERIAL PRIMARY KEY,
    title varchar UNIQUE
);

CREATE TABLE catalog.store_categories
(
    id        SERIAL PRIMARY KEY,
    title     varchar(30) UNIQUE,
    parent_id bigint
);

CREATE OR REPLACE VIEW catalog.store_v_categories_tree AS
(
SELECT c1.id,
       c1.title,
       parent.id    AS parent_id,
       parent.title AS parent_title
FROM catalog.store_categories c1
         LEFT JOIN catalog.store_categories parent ON c1.parent_id = parent.id
ORDER BY title
    );

CREATE INDEX idx_parent_id ON catalog.store_categories (parent_id);


CREATE TABLE catalog.store_products
(
    id                SERIAL PRIMARY KEY,
    title             varchar NOT NULL UNIQUE,
    category_id       bigint  NOT NULL,
    brand_id          bigint  NOT NULL,
    description       varchar NOT NULL DEFAULT '',
    short_description varchar NOT NULL DEFAULT '',
    created_at        timestamp        DEFAULT now(),
    updated_at        timestamp,

    FOREIGN KEY (brand_id) REFERENCES catalog.store_brands (id),
    FOREIGN KEY (category_id) REFERENCES catalog.store_categories (id)
);

CREATE INDEX products_title_idx ON catalog.store_products (title);


CREATE TABLE catalog.store_product_variants
(
    id         SERIAL PRIMARY KEY,
    product_id bigint         NOT NULL,
    title      varchar        NOT NULL,
    price      DECIMAL(12, 2) NOT NULL DEFAULT 0.00,
    currency   char(3)        NOT NULL,
    -- nullable so that several variants without a code don't collide on UNIQUE
    sku        varchar        NULL UNIQUE,
    barcode    varchar        NULL UNIQUE,
    created_at timestamp               DEFAULT now(),
    updated_at timestamp,

    FOREIGN KEY (product_id)
        REFERENCES catalog.store_products (id)
        ON DELETE CASCADE
);

CREATE INDEX catalog_products_variants_title_idx ON catalog.store_product_variants (title);