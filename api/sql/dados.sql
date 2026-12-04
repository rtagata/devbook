insert into usuarios (nome, nick, email, senha) values
("Usuario 1", "usuario1", "usuario1@email.com", "$2a$10$RTaZIDEQsiivM6HZSperRu4ibDjzqFUcEjpXpRxpHiZ88hwl9xGdC"),
("Usuario 1", "usuario2", "usuario2@email.com", "$2a$10$RTaZIDEQsiivM6HZSperRu4ibDjzqFUcEjpXpRxpHiZ88hwl9xGdC"),
("Usuario 3", "usuario3", "usuario3@email.com", "$2a$10$RTaZIDEQsiivM6HZSperRu4ibDjzqFUcEjpXpRxpHiZ88hwl9xGdC");


insert into seguidores (usuario_id, seguidor_id) values
(1, 2),
(3, 1),
(1, 3);
