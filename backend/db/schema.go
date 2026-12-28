package db

const schema = `
CREATE TABLE IF NOT EXISTS igdb_cache (cache_key TEXT PRIMARY KEY, payload BLOB NOT NULL, expires_at INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS users (id INTEGER PRIMARY KEY, email TEXT NOT NULL UNIQUE, password_hash TEXT NOT NULL, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP);
CREATE TABLE IF NOT EXISTS products (id INTEGER PRIMARY KEY, name TEXT NOT NULL, slug TEXT NOT NULL UNIQUE, description TEXT NOT NULL, image_url TEXT NOT NULL DEFAULT '', platform TEXT NOT NULL, region TEXT NOT NULL, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP);
CREATE TABLE IF NOT EXISTS original_genres (slug TEXT PRIMARY KEY, genres TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS catalogue_metadata (product_id INTEGER PRIMARY KEY REFERENCES products(id), igdb_id INTEGER NOT NULL UNIQUE, genres TEXT NOT NULL, platforms TEXT NOT NULL, release_date INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS sellers (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE);
CREATE TABLE IF NOT EXISTS offers (id INTEGER PRIMARY KEY, product_id INTEGER NOT NULL REFERENCES products(id), seller_id INTEGER NOT NULL REFERENCES sellers(id), price_cents INTEGER NOT NULL CHECK(price_cents >= 0), stock INTEGER NOT NULL CHECK(stock >= 0), active INTEGER NOT NULL DEFAULT 1 CHECK(active IN (0,1)), UNIQUE(product_id, seller_id));
CREATE TABLE IF NOT EXISTS homepage_blocks (id INTEGER PRIMARY KEY, type TEXT NOT NULL CHECK(type IN ('banner','products')), title TEXT NOT NULL, position INTEGER NOT NULL, image_url TEXT, link_url TEXT);
CREATE TABLE IF NOT EXISTS homepage_block_products (block_id INTEGER NOT NULL REFERENCES homepage_blocks(id), product_id INTEGER NOT NULL REFERENCES products(id), position INTEGER NOT NULL, PRIMARY KEY(block_id, product_id));
CREATE TABLE IF NOT EXISTS homepage_banner_content (block_id INTEGER PRIMARY KEY REFERENCES homepage_blocks(id), description TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS homepage_promotion (id INTEGER PRIMARY KEY, tagline TEXT NOT NULL, primary_label TEXT NOT NULL, secondary_label TEXT NOT NULL, secondary_url TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS trending_searches (position INTEGER PRIMARY KEY, term TEXT NOT NULL UNIQUE);
CREATE TABLE IF NOT EXISTS homepage_platform_tiles (platform TEXT PRIMARY KEY, label TEXT NOT NULL, description TEXT NOT NULL, position INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS orders (id INTEGER PRIMARY KEY, user_id INTEGER NOT NULL REFERENCES users(id), status TEXT NOT NULL, total_cents INTEGER NOT NULL CHECK(total_cents >= 0), idempotency_key TEXT NOT NULL, request_fingerprint TEXT NOT NULL, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, UNIQUE(user_id, idempotency_key));
CREATE TABLE IF NOT EXISTS order_items (id INTEGER PRIMARY KEY, order_id INTEGER NOT NULL REFERENCES orders(id), offer_id INTEGER NOT NULL REFERENCES offers(id), product_name TEXT NOT NULL, seller_name TEXT NOT NULL, unit_price_cents INTEGER NOT NULL CHECK(unit_price_cents >= 0), quantity INTEGER NOT NULL CHECK(quantity > 0));
CREATE TABLE IF NOT EXISTS digital_keys (id INTEGER PRIMARY KEY, order_item_id INTEGER NOT NULL REFERENCES order_items(id), key_value TEXT NOT NULL UNIQUE);
`

// Seed the whole sample catalogue only when the products table is empty.
const seed = `
INSERT INTO products (id,name,slug,description,platform,region,launcher) VALUES
 (1,'Hades II','hades-ii','Battle beyond the Underworld in this action roguelike.','PC','Global','Steam'),
 (2,'Stardew Valley','stardew-valley','Build a new life on your own farm.','PC','Global','Steam'),
 (3,'Hollow Knight','hollow-knight','Explore a vast, interconnected underground kingdom.','PC','Europe','Steam'),
 (4,'Minecraft: Java & Bedrock Edition','minecraft-java-bedrock','Create, explore and survive in a world of blocks.','PC','Europe',''),
 (5,'ELDEN RING','elden-ring','Explore the Lands Between in an open-world action RPG.','PC','Global','Steam'),
 (6,'Forza Horizon 5','forza-horizon-5','Race across the vibrant landscapes of Mexico.','Xbox One','Global','');
INSERT OR IGNORE INTO sellers (id,name) VALUES (1,'Gameverse'),(2,'Pixel Keys'),(3,'Digital Realm');
INSERT INTO offers (product_id,seller_id,price_cents,stock) VALUES
 (1,1,2199,20),(1,2,2299,12),(2,1,899,30),(2,3,950,15),
 (3,2,799,25),(3,3,849,10),(4,1,1799,14),(4,2,1899,18),
 (5,2,2999,15),(5,3,3199,9),(6,1,2499,12),(6,3,2699,11);
INSERT INTO homepage_blocks (id,type,title,position,link_url) VALUES (1,'banner','Discover your next favourite game',1,'/store'),(2,'products','Popular games',2,'/store'),(3,'products','Great deals',3,'/store');
INSERT INTO homepage_block_products (block_id,product_id,position) VALUES (2,1,1),(2,2,2),(2,3,3),(3,4,1),(3,5,2),(3,6,3);
`
