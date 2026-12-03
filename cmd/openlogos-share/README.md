# Hospedar os compartilhamentos do OpenLogos

O OpenLogos Share publica uma cópia de uma lição ou de um quadro em `https://seudominio.com.br/s/...`. Quem tem o link pode ler o conteúdo e as notas incluídas, consultar gabaritos e mover ou ampliar a visualização dos quadros.

## Teste no Windows

Na raiz do repositório, compile o servidor e inicie-o com um token aleatório. Abra o aplicativo em outra sessão do PowerShell com os mesmos valores de `OPENLOGOS_SHARE_URL` e `OPENLOGOS_SHARE_TOKEN`.

```powershell
go build -o dist/OpenLogosShare.exe ./cmd/openlogos-share
$env:OPENLOGOS_SHARE_URL = 'http://127.0.0.1:8080'
$env:OPENLOGOS_SHARE_TOKEN = [Convert]::ToHexString([Security.Cryptography.RandomNumberGenerator]::GetBytes(32))
.\dist\OpenLogosShare.exe -data-dir .\dist\shares-local
```

No aplicativo, abra a lição ou o quadro e clique em **Compartilhar**. O endereço local abre no computador que executa o servidor.

## Dimensionar uma VPS para vários sites

Comece com **Linux e 2 GB de RAM** para o OpenLogos Share, um portfólio estático e sites leves de baixo tráfego. Considere **4 GB** se for rodar vários serviços dinâmicos, banco de dados ou compilar aplicações na própria VPS. Os projetos compartilham CPU, memória e disco. Acompanhe o consumo para decidir quando ampliar o plano.

| Provedor | 2 GB | 4 GB |
| --- | --- | --- |
| [Locaweb VPS Linux](https://www.locaweb.com.br/servidor-vps/) | R$ 525,60 por 24 meses (R$ 21,90/mês), renovação equivalente a R$ 31,92/mês | R$ 789,60 por 24 meses (R$ 32,90/mês), renovação equivalente a R$ 63,92/mês |
| [Amazon Lightsail Linux com IPv4 público](https://aws.amazon.com/pt/lightsail/pricing/) | US$ 12/mês | US$ 24/mês |

Valores consultados em novembro de 2026. A Locaweb divulga valores promocionais equivalentes por mês para a contratação de 24 meses. Para o Lightsail, confira no painel as condições da região de São Paulo e associe um IPv4 fixo antes de configurar o DNS. [Regiões do Lightsail](https://docs.aws.amazon.com/pt_br/lightsail/latest/userguide/understanding-regions-and-availability-zones-in-amazon-lightsail.html) · [IP fixo do Lightsail](https://docs.aws.amazon.com/lightsail/latest/userguide/understanding-static-ip-addresses-in-amazon-lightsail.html)

Um registro `.com.br` de **R$ 40 por ano** permite usar o domínio principal e criar subdomínios para outros projetos. Cada link do OpenLogos usa um caminho `/s/...` nessa mesma origem pública. [Registro.br](https://registro.br/dominio)

## Publicar em um domínio

1. Na VPS, compile com `go build -o openlogos-share ./cmd/openlogos-share`.
2. Configure `OPENLOGOS_SHARE_URL=https://seudominio.com.br` e `OPENLOGOS_SHARE_TOKEN` com um segredo aleatório. Execute `./openlogos-share -listen 127.0.0.1:8080 -data-dir /var/lib/openlogos-share` como serviço com acesso a essa pasta.
3. Crie registros DNS `A` para o domínio e os subdomínios usados, todos apontando para o IPv4 da VPS. Libere as portas 80 e 443 para o Caddy e mantenha as portas internas dos aplicativos em `127.0.0.1`. Configure o Caddy com os blocos dos sites que for publicar.
4. Abra o OpenLogos com a mesma URL pública e o mesmo token. O token autoriza publicar e fica com quem administra a instalação.

O Caddyfile abaixo serve o portfólio da pasta `/srv/portfolio`, encaminha o OpenLogos à porta 8080 e um segundo aplicativo à porta 8081. [HTTPS automático](https://caddyserver.com/docs/automatic-https) · [Exemplos de Caddyfile](https://caddyserver.com/docs/caddyfile/patterns)

```caddyfile
seudominio.com.br {
	reverse_proxy 127.0.0.1:8080
}

portfolio.seudominio.com.br {
	root * /srv/portfolio
	file_server
}

projeto.seudominio.com.br {
	reverse_proxy 127.0.0.1:8081
}
```

Faça backup de `-data-dir` para manter os links ao trocar de servidor. Para retirar um compartilhamento, remova o arquivo `<id>.json` correspondente dessa pasta. As páginas pedem aos buscadores que não indexem conteúdo. Cada link pode ser repassado por quem o recebe.
