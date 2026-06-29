CREATE EXTENSION IF NOT EXISTS "pgcrypto";

 

CREATE TABLE menu_categories (
    sysid INT GENERATED ALWAYS AS IDENTITY,
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(50) NOT NULL UNIQUE,
    display_cardinality INT NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    start_dt TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    end_date TIMESTAMPTZ null,
    created_dt TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_dt TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

create TABLE menu_items (
    sysid INT GENERATED ALWAYS AS IDENTITY,
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    category_id UUID NOT NULL,
    name VARCHAR(150) NOT NULL,
    description TEXT,
    price NUMERIC(10,2) NOT NULL,
    qty INT NOT NULL DEFAULT 0,
    is_available BOOLEAN NOT NULL DEFAULT TRUE,
    created_dt TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_dt TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_menu_category
        FOREIGN KEY(category_id)
        REFERENCES menu_categories(id)
);


CREATE TABLE orders (
    sysid INT GENERATED ALWAYS AS IDENTITY, 
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    status VARCHAR(30) NOT NULL,
    total NUMERIC(10,2) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

create table order_detail
(
    sysid INT GENERATED ALWAYS AS IDENTITY,
    created_dt TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    order_id UUID NOT NULL,
    menu_item_id UUID NOT NULL,
    quantity INT NOT NULL,
    unit_price NUMERIC(10,2) NOT NULL,
    subtotal NUMERIC(10,2) NOT NULL,
    CONSTRAINT fk_order
        FOREIGN KEY(order_id)
        REFERENCES orders(id)
        ON DELETE CASCADE,
    CONSTRAINT fk_menu_item
        FOREIGN KEY(menu_item_id)
        REFERENCES menu_items(id)
);

);
/*
Status Legend:
PENDING_PAYMENT
PAID
IN_KITCHEN
READY
COMPLETED
CANCELLED
PAYMENT_FAILED
*/



select * from menu_categories


CREATE TABLE outbox_events (
   sysid INT GENERATED ALWAYS AS IDENTITY,
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id UUID NOT NULL UNIQUE,
    aggregate_type VARCHAR(50) NOT NULL,
    aggregate_id UUID NOT NULL,
    event_type VARCHAR(100) NOT NULL,
    payload JSONB NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    retry_count INT NOT NULL DEFAULT 0,
    created_dt TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_dt TIMESTAMPTZ
);

/^
OrderCreated
PaymentSucceeded
InventoryReserved
OrderCompleted
*/

CREATE TABLE processed_events (
    sysid INT GENERATED ALWAYS AS IDENTITY,
    event_id UUID PRIMARY KEY,
    processed_dt TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

/*Test data*/

SELECT
    c.name AS category,
    m.name,
    price,
    qty,
    is_available
FROM menu_items m
JOIN menu_categories c
ON c.id=m.category_id
ORDER BY c.display_cardinality,m.name;


SELECT a.id, b.name as category, a.description, name, price, qty, is_available
									FROM menu_items a inner join menu_categories b on b.id = a.category_id