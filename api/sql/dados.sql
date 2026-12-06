insert into usuarios (nome, nick, email, senha) values
("Usuario 1", "usuario1", "usuario1@gmail.com", "$2a$10$RTaZIDEQsiivM6HZSperRu4ibDjzqFUcEjpXpRxpHiZ88hwl9xGdC"),
("Usuario 1", "usuario2", "usuario2@gmail.com", "$2a$10$RTaZIDEQsiivM6HZSperRu4ibDjzqFUcEjpXpRxpHiZ88hwl9xGdC"),
("Usuario 3", "usuario3", "usuario3@gmail.com", "$2a$10$RTaZIDEQsiivM6HZSperRu4ibDjzqFUcEjpXpRxpHiZ88hwl9xGdC");


insert into seguidores (usuario_id, seguidor_id) values
(1, 2),
(3, 1),
(1, 3);


insert into publicacoes (titulo, conteudo, autor_id) values
("Titulo 1", "Conteudo da publicação 1", 1),
("Titulo 2", "Conteudo da publicação 2", 2),
("Titulo 3", "Conteudo da publicação 3", 3);
