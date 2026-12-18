+++
title = 'Capítulo 3: clientes HTTP'
description = 'Clientes HTTP, InternetDB e Metasploit RPC.'
+++

O capítulo 3 apresenta clientes HTTP e interação com serviços externos. Nesta adaptação do exercício Shodan, consultamos a InternetDB para aprender sobre requisições, respostas JSON e erros com a biblioteca padrão de Go.

A consulta real acessa o serviço externo do Shodan. Para praticar em laboratório sem rede externa, a página do exemplo também apresenta os testes com um servidor HTTP simulado.

O exemplo Metasploit demonstra um segundo formato: chamadas RPC em MessagePack para um serviço executado em um container de laboratório, conectado ao devcontainer por uma rede interna.
