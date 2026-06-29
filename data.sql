INSERT INTO
    menu_items (
        category_id,
        name,
        description,
        price,
        qty,
        is_available
    )
SELECT id, 'Americano', 'Hot Black Coffee', 6.50, 20, TRUE
FROM menu_categories
WHERE
    name = 'Coffee';

    
INSERT INTO menu_items
(category_id,name,description,price,qty,is_available)
SELECT id,'Latte','Fresh Milk Coffee',7.90,18,TRUE
FROM menu_categories
WHERE name='Coffee';

INSERT INTO menu_items
(category_id,name,description,price,qty,is_available)
SELECT id,'Cappuccino','Foamy Coffee',9.90,15,TRUE
FROM menu_categories
WHERE name='Coffee';

INSERT INTO menu_items
(category_id,name,description,price,qty,is_available)
SELECT id,'Mocha','Chocolate x Coffee',11.90,12,TRUE
FROM menu_categories
WHERE name='Coffee';

INSERT INTO menu_items
(category_id,name,description,price,qty,is_available)
SELECT id,'Espresso','Single Shot',5.90,25,TRUE
FROM menu_categories
WHERE name='Coffee';


INSERT INTO menu_items
(category_id,name,description,price,qty,is_available)
SELECT id,'Green Tea','Japanese Green Tea',8.50,25,TRUE
FROM menu_categories
WHERE name='Tea';

INSERT INTO menu_items
(category_id,name,description,price,qty,is_available)
SELECT id,'Earl Grey','Classic Tea',8.90,15,TRUE
FROM menu_categories
WHERE name='Tea';

INSERT INTO menu_items
(category_id,name,description,price,qty,is_available)
SELECT id,'Lemon Tea','Refreshing',9.90,20,TRUE
FROM menu_categories
WHERE name='Tea';


INSERT INTO menu_items
(category_id,name,description,price,qty,is_available)
SELECT id,'Caramel Frappe','Ice Blended',15.90,12,TRUE
FROM menu_categories
WHERE name='Frappe';

INSERT INTO menu_items
(category_id,name,description,price,qty,is_available)
SELECT id,'Mocha Frappe','Chocolate Ice Blend',16.90,10,TRUE
FROM menu_categories
WHERE name='Frappe';

INSERT INTO menu_items
(category_id,name,description,price,qty,is_available)
SELECT id,'Chicken Sandwich','Fresh Sandwich',14.90,8,TRUE
FROM menu_categories
WHERE name='Food';

INSERT INTO menu_items
(category_id,name,description,price,qty,is_available)
SELECT id,'Croissant','Butter Croissant',7.90,20,TRUE
FROM menu_categories
WHERE name='Food';

INSERT INTO menu_items
(category_id,name,description,price,qty,is_available)
SELECT id,'Cheesecake','New York Cheesecake',13.90,5,TRUE
FROM menu_categories
WHERE name='Food';