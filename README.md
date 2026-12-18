# Go e Segurança Cibernética

Repositório pessoal de estudos de **Go (Golang) e Segurança Cibernética**, desenvolvido durante a leitura de *Black Hat Go: Go Programming for Hackers and Pentesters*, de Tom Steele, Chris Patten e Dan Kottmann.

Os códigos são implementações, adaptações e provas de conceito (PoCs) dos exemplos e exercícios do livro. O objetivo é aprender programação, redes, concorrência e conceitos de segurança, documentando em português o funcionamento de cada ferramenta.

São exemplos didáticos, que podem conter simplificações e limitações. Não devem ser tratados como ferramentas prontas para produção.

## Uso educacional e ambiente de laboratório

**Execute os exemplos somente em laboratório controlado, em sistemas próprios ou com autorização explícita do responsável. Nunca execute varreduras, encaminhamento de tráfego ou comandos em sistemas de terceiros sem permissão.**

Neste projeto, “laboratório controlado” significa um ambiente preparado para os testes, como containers, máquinas virtuais ou uma rede de laboratório, com alvos e permissões definidos. A recomendação é manter os experimentos locais, dentro do devcontainer e de outros recursos de laboratório sob seu controle.

- Não utilize os exemplos contra serviços públicos, redes corporativas ou dispositivos de terceiros sem autorização explícita e um escopo de teste definido.
- Não exponha à internet os servidores e serviços de laboratório, especialmente o exemplo de execução de comandos.
- Verifique os endereços, as portas e os efeitos de cada programa antes de executá-lo. Estar em um container não torna o destino da conexão automaticamente local.
- Os comandos executados no devcontainer podem acessar os volumes montados, incluindo os arquivos do projeto.

**Atenção aos scanners:** os exemplos estudados mantêm `scanme.nmap.org` como destino, seguindo os exercícios. Portanto, executá-los faz conexões externas. Eles não devem ser confundidos com testes locais nem executados sem verificar a autorização e as condições do serviço. Para experimentar com alvos locais, crie uma variante separada do exemplo, preservando a versão documentada.

Este repositório não concede autorização para testar qualquer sistema. A finalidade educacional do material não substitui a permissão do responsável pelo ambiente. Cabe a quem executa os exemplos respeitar as autorizações, os limites do laboratório e as regras aplicáveis.

## Conteúdo estudado

A documentação acompanha os exemplos estudados a partir do capítulo 2 do livro:

| Tema | Diretório | Conceitos |
| --- | --- | --- |
| Scanners TCP | `src/scanner_port/` | Conexões, goroutines, workers, canais e sincronização |
| Servidores de eco e proxy TCP | `src/proxy/` | Leitura e escrita, buffers e encaminhamento bidirecional |
| Execução de comandos | `src/netcat/command_execution/` | Processos, stdin, stdout, stderr e pipes |
| Cliente InternetDB | `src/shodan/` | Requisições HTTP, JSON, cancelamento e tratamento de erros |
| Metasploit RPC | `src/metasploit-minimal/` | MessagePack, autenticação, sessões RPC e Docker Compose |

Cada página inclui o código completo, a explicação dos trechos importantes, instruções de teste e as limitações da implementação.

## Ambiente de desenvolvimento

As ferramentas de desenvolvimento e os comandos do projeto são executados **dentro do devcontainer**. Abra o projeto nesse ambiente e use seus terminais para compilar, executar os exemplos e gerar a documentação.

Os testes dos servidores de eco e do proxy usam as portas 20080 e 20081 no mesmo devcontainer. Inicie apenas uma versão do servidor de eco por vez. O exemplo de execução de comandos usa `127.0.0.1:20082` e deve permanecer restrito ao laboratório local.

O cliente InternetDB consulta uma API externa para obter dados públicos já coletados sobre um IPv4, sem iniciar uma varredura direta. Sua documentação explica os limites dos resultados e como executar testes simulados locais sem rede externa.

O devcontainer usa o `compose.yaml`, que também inicia o serviço Metasploit em uma rede de laboratório sem porta RPC publicada no host. Após essa mudança, recrie o devcontainer para que ele entre na rede. O exemplo usa credenciais exclusivamente didáticas e HTTP sem TLS; consulte a página do capítulo 3 antes de utilizá-lo fora desse laboratório.

## Documentação local

O devcontainer instala o Hugo 0.169.0 na criação e encaminha a porta 1313. No terminal do container, na raiz do projeto:

```sh
hugo server --bind 0.0.0.0
```

Abra `http://localhost:1313/` no navegador. O servidor atualiza as páginas quando os arquivos são alterados. Para gerar a versão estática em `public/`, execute `hugo`; essa pasta é gerada e não precisa ser versionada.

As páginas ficam em `content/`, o layout em `layouts/` e os estilos em `static/`. Acrescente novos capítulos em `content/` conforme os estudos avançarem.

## Versões dos exemplos

Os exemplos considerados terminados são preservados junto da documentação que os explica. Para experimentar uma abordagem diferente, crie outro arquivo ou diretório e documente-o separadamente, mantendo o exemplo original como referência. As páginas incluem uma cópia completa do código correspondente para facilitar o estudo e a consulta histórica.

## Referência

STEELE, Tom; PATTEN, Chris; KOTTMANN, Dan. *Black Hat Go: Go Programming for Hackers and Pentesters*. No Starch Press, 2020.
