-- Включает проверку внешних ключей 
PRAGMA foreign_keys = ON;

-- Таблица для хранения миграций
CREATE TABLE migrations (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    nickname TEXT NOT NULL UNIQUE COLLATE NOCASE,
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL,
    age INTEGER NOT NULL,
    gender TEXT NOT NULL,
    email TEXT NOT NULL UNIQUE COLLATE NOCASE,
    password_hash TEXT NOT NULL,
    is_online BOOLEAN NOT NULL DEFAULT 0, -- 0 = offline, 1 = online
    CHECK(is_online IN (0, 1)),
    CHECK(gender IN ('male', 'female'))
);

CREATE TABLE posts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL, 
    content TEXT NOT NULL, 
    user_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at DATETIME 
);

CREATE TABLE comments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    content TEXT NOT NULL,
    user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    post_id INTEGER REFERENCES posts(id) ON DELETE CASCADE,
    created_at DATETIME 
);

CREATE TABLE categories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    category_name TEXT NOT NULL UNIQUE COLLATE NOCASE
);

CREATE TABLE posts_categories (
    post_id REFERENCES posts (id) ON DELETE CASCADE,
    category_id REFERENCES categories (id) ON DELETE CASCADE,
    PRIMARY KEY (post_id, category_id)
);

-- 0 = dislike , 1 = like 
CREATE TABLE likes ( 
    user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    target_type TEXT NOT NULL,
    target_id INTEGER NOT NULL,
    is_like BOOLEAN NOT NULL,
    CHECK(is_like IN (0, 1)),
    CHECK(target_type IN ('post', 'comment')),
    PRIMARY KEY (user_id, target_type, target_id)
);

CREATE TABLE sessions(
    user_id INTEGER REFERENCES users(id) ON DELETE CASCADE, 
    uuid TEXT NOT NULL UNIQUE,  
    expires_at DATETIME
);

CREATE TABLE private_chat (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    sender_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    recipient_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    content TEXT NOT NULL, 
    created_at DATETIME 
);

-- To get the latest message between two users
CREATE TABLE dialogs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user1 INTEGER REFERENCES users(id) ON DELETE CASCADE,
    user2 INTEGER REFERENCES users(id) ON DELETE CASCADE,
    last_message TEXT NOT NULL,
    last_message_time DATETIME,
    UNIQUE(user1, user2),
    CHECK(user1 < user2)
);

-- INDEX 
-- Table users
CREATE INDEX idx_users_nickname ON users(nickname);
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_online ON users(is_online);

-- Table posts
CREATE INDEX idx_posts_user_id ON posts(user_id);
CREATE INDEX idx_posts_created_at ON posts(created_at DESC);

-- Table comments
CREATE INDEX idx_comments_post_id ON comments(post_id);
CREATE INDEX idx_comments_user_id ON comments(user_id);
CREATE INDEX idx_comments_created_at ON comments(created_at DESC);

-- Table posts_categories 
CREATE INDEX idx_postcat_post_id ON posts_categories(post_id);
CREATE INDEX idx_postcat_category_id ON posts_categories(category_id);

-- Table likes 
CREATE INDEX idx_likes_target ON likes(target_type, target_id);
CREATE INDEX idx_likes_user ON likes(user_id);

-- Table sessions 
CREATE INDEX idx_sessions_user_id ON sessions(user_id);

-- Table private_chat
CREATE INDEX idx_chat_sender_recipient ON private_chat(sender_id, recipient_id);
CREATE INDEX idx_chat_created_at ON private_chat(created_at ASC);

-- Table dialogs 
CREATE INDEX idx_dialogs_user1 ON dialogs(user1);
CREATE INDEX idx_dialogs_user2 ON dialogs(user2);
CREATE INDEX idx_dialogs_time ON dialogs(last_message_time DESC);

-- Добавление категории 
INSERT INTO categories (category_name) VALUES 
('Animals & Pets'),
('Arts'),
('Business'),
('Education & Career'),
('Fashion & Beauty'),
('Food & Drinks'),
('Funny'),
('Games'),
('Home & Garden'),
('Humanities & Law'),
('Interesting'),
('Memes'),
('Movies & TV'),
('Music'),
('Nature & Outdoors'),
('News & Politics'),
('Places & Travel'),
('Pop Culture'),
('Programming'),
('Q&As'),
('Science'),
('Spooky'),
('Sports'),
('Technology'),
('Vehicles'),
('Wellness');

INSERT INTO users (nickname, first_name, last_name, age, gender, email, password_hash, is_online) VALUES
('Alice', 'Alice', 'Carroll', 18, 'female', 'alice@gmail.com', '$2a$10$ERTx68Zi/n1eV24bmRwbquK2vF51N5tTsbcGrd.GeeZUq43aWN5qK', 0),
('Ethan_Official', 'Ethan', 'Walker', 27, 'male', 'bob@gmail.com', '$2a$10$FKllpG.DO/OjuoTnmqB3Oel1F..5MFeefcuCP6QaCHbhMQy.30O6K', 0),
('Charlie00', 'Charlie', 'Price', 19, 'male', 'charlie@gmail.com', '$2a$10$qwbu3SvDa0vIN.MzsJT0xOLREtJJ7WLecaH7lUxNORHnubkDPlIxa', 0);

-- Вставка постов
INSERT INTO posts (title, content, user_id, created_at) VALUES
('The Hidden Power of Daily Routines',
'Many people underestimate the impact that daily routines have on their long-term success, emotional stability, and overall happiness. We often think that only big events and dramatic changes can transform our lives, but in reality, our everyday habits shape who we become far more than the rare highlights. A routine is not just a schedule; it’s a system for guiding your energy, managing your time, and training your mind to focus on what truly matters.
One of the reasons routines are so powerful is that they reduce the mental overhead required to make decisions. Every day, we face countless choices, and each one consumes a little bit of our mental energy. By establishing a routine, we eliminate the need to constantly evaluate what to do next. This helps preserve willpower and reduces stress. For example, having a morning routine means you don’t have to think about how to start your day. You simply follow a set of actions that prepare your mind and body for what’s ahead.
Another important element is consistency. When you repeat the same behaviors over time, they become automatic. This frees your brain to focus on more complex tasks instead of wasting energy on basic ones. Routines help you build positive habits with less resistance. Whether it’s reading for 20 minutes, exercising, journaling, or practicing a skill, doing it every day — or at least regularly — dramatically increases your long-term progress. This is why even small habits can lead to surprisingly big results.
A daily routine also establishes structure, and structure brings comfort. Humans function best when they know what to expect. It doesn’t mean your life must be rigid or boring. Instead, a good routine provides a stable foundation that allows you to be more creative and productive. It reduces anxiety because you no longer feel like you’re constantly chasing deadlines or reacting to chaos. Predictability becomes a source of peace.
Moreover, routines protect your time from being consumed by distractions. In the modern world, notifications, social media, and endless digital temptations make it easy to lose focus. A well-designed routine acts as a shield. It creates designated periods for deep work, rest, physical activity, and personal growth. When you commit to these periods, you become far more intentional with your time. Instead of drifting through your day, you create it consciously.
Health is another area where routines are incredibly impactful. Consistent sleep, steady meal times, and regular exercise all contribute to physical wellbeing. Our bodies thrive on rhythm. For instance, going to sleep at the same time every night improves your sleep quality and mental clarity. Even small routines, like stretching in the morning or drinking enough water throughout the day, can have long-term benefits. A healthy routine supports not only your body but also your mood and emotional balance.
There’s also an emotional component to routines. They anchor you during difficult times. When life becomes stressful or overwhelming, sticking to familiar habits can provide stability. It’s like having a compass that keeps you oriented when everything else feels uncertain. A simple routine — like a morning walk or writing down your thoughts — can reduce anxiety and give you a sense of control.
But routines are not just about discipline. They create opportunities for self-discovery and personal growth. By observing your habits and adjusting them intentionally, you can learn a lot about your priorities, your motivation, and your true desires. For example, if you consistently avoid a routine activity, it might mean that the task doesn’t align with your goals — or that you need to break it into smaller, more manageable steps. Designing your routine becomes an exercise in designing your life.
Another surprising benefit of routines is that they can increase creativity. Many people think creativity requires spontaneity, but studies show that structured schedules often create more space for new ideas. When your mind is not overwhelmed by chaos or constantly switching tasks, it has more room to explore, imagine, and innovate. That’s why many successful artists, writers, and entrepreneurs swear by their daily rituals.
Of course, routines should evolve over time. What worked for you a year ago may no longer serve you today. Life changes, and so should your habits. The goal is not to strictly follow a rigid schedule, but to create a system that supports your current priorities and lifestyle. Review your routines regularly. Keep what works, improve what doesn’t, and don’t be afraid to experiment.
Finally, the most powerful aspect of routines is that they enable momentum. Momentum makes progress feel natural instead of forced. When you finish one productive action, you’re more likely to start the next. Over time, this creates a positive cycle of accomplishment, motivation, and confidence. It’s not the intensity of your actions that matters most — it’s the consistency.
In the end, daily routines are not just about productivity. They’re about designing a life that aligns with your values, reduces stress, nurtures your health, and helps you grow. They transform your day not through dramatic changes, but through steady, meaningful actions that accumulate over time. If you want to transform your life, start by transforming your day. Build routines that support your goals, protect your time, and strengthen your mind. The results may come gradually, but they will be profound and long-lasting.', 
1, '2025-09-03 10:00:00'),
('Why Go Is One of the Best Languages for Working With Databases',
'Go has earned a strong reputation as a reliable language for backend development, and one of the areas where it truly shines is working with databases. Whether you are building a simple API, a high-performance microservice, or a large distributed system, Go provides everything you need to interact with relational and NoSQL databases efficiently and cleanly. The combination of concurrency, type safety, and a rich ecosystem makes it uniquely suited for data-intensive applications.
One of the biggest advantages of Go is its standard database/sql package, which defines a common interface for working with SQL databases. Instead of locking you into a specific database implementation, Go allows you to plug in different drivers for MySQL, PostgreSQL, SQLite, or SQL Server. This abstraction gives developers flexibility and keeps codebases easily portable. It also forces a consistent approach to querying, scanning, and handling results across different database engines.
Another major benefit is Go’s concurrency. Database operations often involve waiting: waiting for connections, results, network round-trips, locks, or I/O. With goroutines, Go makes it incredibly easy to run database operations concurrently without introducing complex thread management. You can scale read-heavy or write-heavy operations simply by spinning up additional goroutines. Combined with connection pooling, this can dramatically improve throughput.
Speaking of connection pooling, Go’s sql.DB is not just a connection, but actually a pool of connections designed to manage concurrency. Developers can configure maximum open connections, maximum idle connections, and connection lifetime, which gives fine-grained control over performance. This design encourages efficient resource usage and prevents database overload, a common challenge in high-traffic systems.
Error handling is another area where Go excels. The language encourages explicit, predictable handling of errors at every stage of a database interaction. Instead of silently ignoring issues or throwing exceptions at runtime, Go forces you to consider potential failures. Although sometimes verbose, this approach leads to robust production systems with fewer surprises and easier debugging.
Go also integrates well with ORMs, query builders, and migrations tools. Popular libraries like GORM, sqlc, sqlx, and ent provide different layers of abstraction. sqlx offers lightweight extensions to database/sql, while sqlc generates type-safe Go code directly from SQL queries, making it one of the safest approaches for querying relational databases. Developers can choose a tool depending on their architecture philosophy, whether they prefer handwritten SQL or higher-level abstractions.
Beyond SQL, Go offers excellent support for NoSQL and distributed databases. Official and community-maintained clients for MongoDB, Redis, Cassandra, DynamoDB, and others allow developers to work with document-based, key-value, and column-oriented data stores. Go’s performance and concurrency characteristics are especially valuable in systems where low latency and high throughput are critical.
Go’s simplicity also helps prevent common database-related bugs. The language encourages clear code structure and discourages overengineering. You don’t get magical ORM behavior, dynamic typing issues, or unpredictable reflection-based queries unless you intentionally bring them into your project. This reduces the cognitive load when reading and maintaining database-heavy business logic.
Another powerful aspect is how Go works with migrations. Tools like Goose, Flyway, Migrator, and Atlas help developers version and manage schema changes. Having migrations written directly in Go or defined in SQL makes deployment pipelines smooth and predictable. This is especially beneficial for microservices that evolve rapidly and require precise control over their schema.
Testing database logic in Go is also straightforward. Thanks to interfaces and dependency injection, it’s easy to mock database layers or spin up ephemeral containers for integration tests. With tools like Testcontainers, you can automatically create temporary PostgreSQL, MySQL, or Redis instances during tests, ensuring reproducibility and minimizing flaky results.
Go’s growing ecosystem is another strong point. The community provides endless examples, tutorials, and open-source projects demonstrating best practices for database usage. Many modern cloud-native tools are written in Go and integrate seamlessly with managed databases offered by AWS, GCP, and Azure. This makes Go a natural choice for cloud-based applications.
Finally, performance is a decisive factor. Go binaries are fast, lightweight, and optimized for server workloads. When combined with prepared statements, efficient scanning, and proper indexing, Go can deliver extremely high performance with minimal overhead. This is why so many companies choose Go for their data pipelines, real-time analytics, and high-load APIs.
In conclusion, Go is an exceptional language for working with databases because it balances simplicity with power, providing both low-level control and high-level abstractions. Its concurrency model, standard library design, strong tooling, and reliable performance make it ideal for building modern data-driven applications. Whether you are optimizing SQL queries, building a scalable microservice, or designing a full analytics platform, Go gives you the tools to work with data safely, efficiently, and elegantly.',
2, '2025-09-03 11:00:00'),
('Почему сон и отдых важнее, чем кажется',
'В современном мире мы привыкли жить в постоянной спешке. Нам кажется, что чем больше мы работаем, тем больше успеем, тем ближе будем к успеху и тем быстрее достигнем своих целей. Но правда в том, что организм человека устроен иначе. Без отдыха, без качественного сна, без периодов восстановления тело и мозг начинают работать значительно хуже, чем мы привыкли думать.
Сон — это не просто выключение сознания. Это активный процесс, в котором мозг занимается огромной внутренней работой. Он сортирует информацию, закрепляет воспоминания, освобождает пространство для новых идей, регулирует эмоции и восстанавливает силы. Если человек систематически недосыпает, он начинает терять способность к концентрации, хуже запоминает информацию, эмоционально становится нестабильным и быстрее выгорает.
Важность отдыха проявляется во всём: от физического здоровья до психического состояния. Люди, которые дают себе время расслабиться, лучше справляются со стрессом, становятся продуктивнее и чувствуют себя стабильнее. Часто мы думаем, что отдых — это слабость, что перерыв — это потеря времени. На деле всё наоборот: способность вовремя остановиться — это важнейший инструмент эффективности.
Недостаток сна влияет на гормональный фон. Например, повышается уровень кортизола — гормона стресса, который в долгосрочной перспективе разрушает тело. Нарушается работа иммунной системы, повышается давление, растёт риск заболеваний сердца. Когда человек регулярно спит 6 часов вместо положенных 7–9, он может даже не замечать, как его состояние ухудшается постепенно, почти незаметно, но неизбежно.
Отдых бывает разным. Он может быть активным — прогулка, спорт, смена деятельности. Может быть пассивным — книга, музыка, сон. Но важно одно: отдыхать нужно регулярно, осознанно, а главное — без чувства вины. Мы живём не для того, чтобы быть машинами. Усталость — это сигнал, а не слабость. Она говорит: «Пора остановиться и восстановить силы».
Когда человек учитывает отдых в своём расписании так же строго, как и работу, его жизнь становится более сбалансированной. И самое удивительное — он реально начинает успевать больше. Выспавшийся мозг думает быстрее, принимает лучшие решения и реже допускает ошибки. Человек становится спокойнее, увереннее, внимательнее и эмоционально устойчивее.
Поэтому один из лучших шагов, которые можно сделать для своей жизни — поставить сон и отдых в приоритет. Не после работы. Не когда появится свободное время. А как фундамент. Как обязательный элемент дня. Потому что без него вся система рано или поздно сломается.
Берегите себя. Позвольте себе отдыхать. Сон — это не роскошь. Это необходимость. Это инвестиция в здоровье, продуктивность и качество жизни.',
3, '2025-09-03 12:00:00'),
('Why “Atomic Habits” Is One of the Most Transformative Books You Can Read',
'There are many self-help and productivity books on the market, but few have had as much impact as James Clear’s “Atomic Habits.” What makes this book so powerful is not just the advice it offers, but the way it reframes personal growth. Instead of chasing motivation, relying on willpower, or waiting for big life changes, Clear shows how small daily actions shape who we become. The book argues that habits are the compound interest of self-improvement, and once you truly understand this idea, everything—from work to health to relationships—begins to shift.
The central concept of the book is that tiny, consistent habits can lead to massive long-term transformation. It’s easy to underestimate the value of a habit that takes only two minutes or seems insignificant on its own. But Clear explains that habits function like financial investments: small contributions accumulate over time. When you improve by just one percent each day, the results become extraordinary after months and years. This idea alone is enough to change how people approach growth.
Clear also challenges the idea that motivation is the key to change. Motivation is unreliable—some days it’s strong, other days it’s nonexistent. Instead of relying on motivation, “Atomic Habits” teaches you to design an environment that supports the behaviors you want. If your surroundings make good habits easier and bad habits harder, you no longer need constant willpower. This concept of environment design is one of the most actionable lessons in the book.
Another major takeaway is the distinction between goals and systems. Many people set goals—lose weight, save money, write a book—but fail to create systems that support those goals. The book argues that goals define a direction, but systems are what lead to results. If you commit to the process rather than the outcome, progress becomes inevitable. This shift in perspective is liberating because it removes pressure and encourages consistency.
The book introduces the four laws of behavior change: make it obvious, make it attractive, make it easy, and make it satisfying. Clear breaks down each law in a practical, real-world way. For example, if you want to start reading more, you could place a book on your pillow every morning so that you naturally reach for it at night. If you want to eat healthier, you could keep nutritious snacks visible and junk food out of sight. These small environmental cues have outsized effects on behavior.
Identity-based habits are also a central theme. Instead of saying “I want to become a person who exercises,” Clear suggests saying “I am a person who exercises.” When habits become part of your identity, you no longer have to force yourself—you simply act in alignment with who you believe you are. This is one of the most psychologically powerful ideas in the book, and many readers credit it for helping them build lasting change.
“Atomic Habits” is full of examples from athletes, entrepreneurs, scientists, and everyday individuals who applied Clear’s principles and achieved remarkable results. These stories make the book not only informative but deeply inspiring. They show that transformation is possible for anyone, not just highly disciplined people. Clear’s writing style is simple, engaging, and free from unnecessary jargon, making the book easy to read yet packed with insight.
Ultimately, the reason “Atomic Habits” is so transformative is that it gives readers a blueprint for change that is realistic and sustainable. Instead of overwhelming you with unrealistic expectations, the book empowers you to start small—so small that failure feels almost impossible. And once you build momentum, those small habits become the foundation for major improvements.
If you’re looking for a book that can genuinely help you understand yourself better, change your routines, and create a more intentional life, “Atomic Habits” is a must-read. Its lessons are simple but profound, and they continue to resonate long after you turn the final page.',
3, '2025-09-03 13:00:00'),
('Как структурировать Go-проект: важные принципы из project-layout',
'Многие разработчики, начинающие работать с Go, сталкиваются с вопросом: «Как правильно структурировать проект?» Несмотря на то что Go не навязывает строгую структуру, сообщество выработало определённые подходы, которые помогают поддерживать проект чистым, удобным и расширяемым. Один из самых популярных ориентиров — репозиторий golang-standards/project-layout. Важно понимать, что это не официальный стандарт, а набор рекомендаций, из которых нужно брать только то, что пригодится вашим задачам.
Первое, что стоит вынести из project-layout — это разделение кода по назначению, а не по слоям. В отличие от типичных MVC или многослойных архитектур, Go-сообщество предпочитает организацию по смыслу. Это означает, что главный каталог проекта обычно содержит директорию cmd. В ней располагаются исполняемые файлы приложения. Например, если у вас есть сервис api и отдельный worker, вы можете создать cmd/api и cmd/worker. Каждый каталог содержит свой main.go, который собирает приложение, но вся логика хранится в других пакетах.
Следующий важный элемент — каталог internal. Он используется для кода, который должен быть скрыт от внешнего использования. Всё, что помещено в internal, не может быть импортировано из других модулей. Это отличный способ ограничить границы пакетов и защититься от неправильного использования внутренних компонентов. Например, можно хранить в internal репозитории, бизнес-логику, вспомогательные сервисы или низкоуровневые слои.
Каталог pkg также присутствует в project-layout, но использовать его следует осторожно. Его идея — размещать код, который можно переиспользовать в других проектах. Однако если вы не создаёте библиотеку или действительно публичные пакеты, этот каталог часто просто не нужен. Многие разработчики предпочитают не плодить уровни абстракции и держать код либо в internal, либо в отдельных модулях.
Ещё одна хорошая идея — хранить конфигурации, миграции, статические файлы и шаблоны в отдельных каталогах. Например, configs может содержать YAML/JSON файлы, migrations — файлы миграций для базы данных, а web или static — веб-ресурсы. Это делает проект более предсказуемым и облегчает навигацию.
Важно также уделить внимание директории for tools. Например, в project-layout есть каталог tools, куда можно выносить зависимости для генераторов кода, линтеров и других утилит. Это позволяет фиксировать версии инструментов и упрощает CI/CD.
Тестирование в Go можно организовать прямо рядом с пакетами: файлы *_test.go лежат в тех же директориях, что и основной код. project-layout придерживается этого практичного подхода, не усложняя структуру.
Главная мысль, которую стоит вынести: не нужно слепо копировать всю структуру из project-layout. Она огромная, универсальная, но далеко не вся нужна для большинства сервисов. Используйте только те каталоги, которые действительно отражают организацию вашего приложения. Например, для большинства API-сервисов достаточно иметь cmd/, internal/, configs/, migrations/ и, возможно, pkg/ если проект растёт.
Go хорош тем, что не требует жёсткой структуры. Но лучшие практики, подчёркиваемые project-layout, помогают создавать понятные, поддерживаемые и масштабируемые проекты. Главное — простота, ясность и минимализм.',
2, '2025-09-03 14:00:00');


-- Привязка постов к категориям
INSERT INTO posts_categories (post_id, category_id) VALUES
(1, 4), 
(1, 11),
(1, 26),
(2, 19),
(2, 24),
(3, 4), 
(3, 11),
(3, 26),
(4, 4),
(4, 10),
(4, 26),
(5, 19),
(5, 24);