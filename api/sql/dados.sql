insert into usuarios (nome, nick, email, senha) values
('Usuario 1', 'usuario1', 'usuario1@email.com', '$2a$10$87AbqtiDFp/wWq0lYAdKBu7/2AWzZFX1yPVlr1TZH5PCbkNfHGafO'),
('Usuario 2', 'usuario2', 'usuario2@email.com', '$2a$10$87AbqtiDFp/wWq0lYAdKBu7/2AWzZFX1yPVlr1TZH5PCbkNfHGafO'),
('Usuario 3', 'usuario3', 'usuario3@email.com', '$2a$10$87AbqtiDFp/wWq0lYAdKBu7/2AWzZFX1yPVlr1TZH5PCbkNfHGafO');


insert into seguidores (usuario_id, seguidor_id) values
(1, 2),
(3, 1),
(1, 3);
