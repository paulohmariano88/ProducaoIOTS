create database if not exists db_producao;

use db_producao;

create table if not exists fabrica(id integer primary key auto_increment, nome varchar(255) not null, 
								   status boolean default true);

create table if not exists posto(id integer primary key auto_increment, nome varchar(255), 
								 status boolean default true, fabrica_id integer not null,
                                 foreign key (fabrica_id) references fabrica(id));
                                 
create table if not exists producao(id integer primary key auto_increment, quantidade integer not null,
									tempo timestamp not null, posto_id integer not null, 
                                    foreign key (posto_id) references posto(id));
                                    

create table if not exists parada_posto(id integer primary key auto_increment, id_posto integer not null, 
								  dt_inicial timestamp, dt_final timestamp, tipo_parada integer default 1,
                                  foreign key(id_posto) references posto(id));

CREATE INDEX idx_fabrica_nome ON fabrica(nome);