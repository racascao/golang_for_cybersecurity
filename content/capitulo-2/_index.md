+++
title = 'Capítulo 2: redes TCP'
description = 'Scanners, eco, proxy TCP e execução de comandos, com laboratório local.'
+++

Este capítulo acompanha a evolução de ferramentas que usam TCP. Primeiro, três scanners mostram como iniciar conexões e organizar tarefas. Depois, dois servidores de eco e um proxy mostram como aceitar clientes e transportar bytes nos dois sentidos. Por fim, um exemplo inspirado no Netcat liga a conexão à entrada e à saída de um processo local.

Cada página traz o código completo da versão estudada, uma leitura detalhada dos trechos e os limites do comportamento observado. As versões concluídas são preservadas; uma experimentação deve ganhar outro arquivo ou diretório e sua própria explicação.

## Percurso de estudo

| Etapa | Exemplo | Pergunta principal |
| --- | --- | --- |
| 1 | [Scanner básico](scanner-basico/) | Como estabelecer uma conexão e interpretar seu resultado? |
| 2 | [Scanner com goroutines](scanner-goroutines/) | Como sobrepor esperas de rede e aguardar todas as tarefas? |
| 3 | [Scanner com workers](scanner-workers/) | Como distribuir trabalhos e encerrar os canais com segurança? |
| 4 | [Eco TCP](eco-tcp/) | Como aceitar um cliente e devolver os bytes recebidos? |
| 5 | [Eco com buffer](eco-buffer/) | Como transformar o fluxo de bytes em linhas e esvaziar a saída? |
| 6 | [Proxy TCP](proxy-tcp/) | Como ligar duas conexões com cópias nos dois sentidos? |
| 7 | [Netcat: execução de comandos](netcat-comandos/) | Como ligar uma conexão ao stdin, stdout e stderr de um shell? |

## Conceitos que atravessam os exemplos

TCP é um transporte orientado a conexão e fornece um fluxo de bytes ordenado. A aplicação ainda precisa definir suas mensagens: nem o tamanho de um pacote nem uma chamada de escrita estabelecem, por si só, onde termina uma mensagem lida por outra aplicação.

`Dial` inicia uma conexão. `Listen` cria um ponto de escuta. `Accept` entrega uma conexão com um cliente. A partir daí, `Read` e `Write` trabalham com bytes, enquanto `Close` participa do encerramento e da liberação de recursos.

Concorrência ajuda a atender várias operações que esperam pela rede. Ela também exige decidir quem cria o trabalho, quem o consome, quem guarda o resultado e quem sabe que o processamento acabou. Os scanners e o proxy fazem escolhas diferentes para essas responsabilidades.

## Preparar o laboratório

Use os terminais do mesmo devcontainer e execute os comandos a partir dos diretórios indicados. As portas 20080, 20081 e 20082 pertencem ao laboratório; a 1313 é do site Hugo.

| Porta | Processo | Observação |
| --- | --- | --- |
| 20080 | Um dos servidores de eco | Escolha a versão direta **ou** a versão com buffer |
| 20081 | Proxy | Conecta ao eco em `localhost:20080` |
| 20082 | Execução de comandos | Shell local com listener em `127.0.0.1` |
| 1313 | Hugo | Documentação; não participa do tráfego de eco |

`localhost` e `127.0.0.1` dentro do devcontainer referem-se ao próprio container. O teste com todos os processos nele não exige encaminhamento dessas portas para o host. Evite iniciar duas instâncias usando a mesma porta.

Os comandos com Telnet anotados nos arquivos estão reproduzidos nas páginas dos exemplos. Para conferir se o cliente está disponível, execute `command -v telnet` no devcontainer. O cliente Python abaixo é uma alternativa caso não esteja. Nenhuma ferramenta de teste precisa ser instalada no host.

Os scanners mantêm `scanme.nmap.org` como alvo fixo: suas execuções fazem conexões externas e dependem das condições e autorizações de uso do serviço. Os testes dos ecos e do proxy descritos aqui são locais.

## Testar eco sem Telnet

Com o servidor já iniciado, execute no terminal do devcontainer:

```sh
python3 - <<'PY'
import socket

message = b"ola laboratorio\n"
with socket.create_connection(("127.0.0.1", 20080), timeout=3) as conn:
    conn.sendall(message)
    reply = bytearray()
    while len(reply) < len(message):
        chunk = conn.recv(len(message) - len(reply))
        if not chunk:
            raise RuntimeError("Conexao encerrada antes do eco completo")
        reply.extend(chunk)
    assert bytes(reply) == message, (reply, message)
    print("Eco recebido:", repr(bytes(reply)))
PY
```

Para exercitar o proxy, inicie o eco e o proxy e troque a porta do cliente acima para `20081`. A mensagem inclui `\n`, então também serve para o eco com buffer. Esse cliente é um trecho de laboratório, não uma alteração dos arquivos de ferramentas concluídas.

`sendall` tenta enviar a mensagem inteira ou sinaliza erro. O laço de `recv` acumula bytes porque uma resposta pode chegar dividida em várias leituras. O timeout limita a espera desse cliente de teste. Ele não adiciona prazos aos servidores ou ao proxy.

Um resultado esperado é `Eco recebido: b'ola laboratorio\\n'`. Isso confirma o percurso da mensagem de teste, não o tratamento de todos os erros ou de todos os tipos de encerramento de conexão.

## Observar a diferença do delimitador

Faça este teste uma vez com o eco direto e depois com o eco com buffer, parando o primeiro antes de iniciar o segundo:

```sh
python3 - <<'PY'
import socket

with socket.create_connection(("127.0.0.1", 20080), timeout=3) as conn:
    conn.sendall(b"sem quebra")
    conn.settimeout(1)
    try:
        print("Antes de Enter:", repr(conn.recv(1024)))
    except socket.timeout:
        print("Ainda nao houve resposta no prazo de 1 segundo")
    conn.sendall(b"\n")
    conn.settimeout(3)
    print("Depois de Enter:", repr(conn.recv(1024)))
PY
```

No eco direto, os primeiros bytes podem voltar antes da quebra de linha. Na versão com `ReadString`, o programa espera o delimitador para responder. Esse teste exploratório mostra o que cada `recv` observou, sem presumir fronteiras de mensagens; atraso na rede ou no agendamento também pode afetar o prazo de um segundo.

## Conferir sem fazer conexões

É possível compilar separadamente cada arquivo:

```sh
go test ./src/scanner_port/basic/main.go
go test ./src/scanner_port/with_goroutines/main.go
go test ./src/scanner_port/with_workers/main.go
go test ./src/proxy/echo_reply/main.go
go test "./src/proxy/echo_reply _with_buffer/main.go"
go test ./src/proxy/tcp_client/main.go
go test ./src/netcat/command_execution/main.go
```

Com esses exemplos sem testes Go, a saída `[no test files]` indica que a compilação funcionou. Ela não substitui os experimentos de rede descritos nas páginas.

## Referências complementares

A biblioteca padrão detalha os contratos de [net](https://pkg.go.dev/net), [io](https://pkg.go.dev/io), [bufio](https://pkg.go.dev/bufio) e [sync](https://pkg.go.dev/sync). Consulte também as referências específicas ao final de cada ferramenta.

