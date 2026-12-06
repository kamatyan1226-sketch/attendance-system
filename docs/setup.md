# 開発環境の構築手順（Windows + WSL2）

最終更新：2026-12-06

## 構成

Windows の中で Ubuntu（WSL2）を動かし、開発はすべて Ubuntu 側で行う。Docker と VS Code だけは Windows 側に入れて、Ubuntu から使う。

| 置き場所 | もの | 役割 | 入れたバージョン |
| --- | --- | --- | --- |
| Windows | WSL | Windows 上で Linux を動かす仕組み | 3.0.5 |
| Windows | Docker Desktop | コンテナ（PostgreSQL など）を動かす | 4.101.0 |
| Windows | VS Code | エディタ。拡張機能「WSL」で Ubuntu 側のファイルを開く | 1.147.0 |
| Ubuntu | build-essential | make・gcc など、ビルドに使う道具 | make 4.4.1、gcc 15.2.0 |
| Ubuntu | Go | バックエンドの言語 | 1.27.4 |
| Ubuntu | nvm | Node.js のバージョン管理 | 0.40.8 |
| Ubuntu | Node.js・npm | フロントエンドの実行環境 | Node.js 26.14.0（LTS）、npm 11.21.3 |
| Ubuntu | Git | ソースコード管理（Ubuntu に最初から入っている） | 2.53.0 |

プロジェクトのファイルは Ubuntu 側の `~/projects/` に置く。Windows 側のフォルダ（`/mnt/c/...`）に置くと、ビルドやファイル監視が遅くなる。

## 事前の確認コマンド

入っているものを先に確かめて、足りないものだけを入れる。全部入れ終わったあとの確認にも使う。

**Windows 側**（PowerShell）

```powershell
wsl --status          # WSLが入っているか
wsl -l -v             # 入っているLinuxとWSLのバージョン（VERSIONが2ならOK）
docker --version      # Docker Desktopが入っているか
code --version        # VS Codeが入っているか
$env:PROCESSOR_ARCHITECTURE   # CPUの種類（AMD64ならDockerはAMD64版）
```

「認識されません」と出たものは、まだ入っていない。

**Ubuntu 側**

```bash
for cmd in git curl make gcc node npm docker; do
  if command -v $cmd >/dev/null 2>&1; then
    printf "%-8s OK   %s\n" "$cmd" "$($cmd --version 2>&1 | head -n 1)"
  else
    printf "%-8s なし\n" "$cmd"
  fi
done
command -v go >/dev/null 2>&1 && echo "go       OK   $(go version)" || echo "go       なし"
[ -s "$HOME/.nvm/nvm.sh" ] && echo "nvm      OK" || echo "nvm      なし"
[ -f "$HOME/.ssh/id_ed25519.pub" ] && echo "SSH鍵    OK" || echo "SSH鍵    なし"
git config --global user.name >/dev/null && echo "git設定  OK" || echo "git設定  なし"
```

Go は `--version` ではなく `go version` でバージョンを表示するので、別の行で確かめている。

## 手順1：WSL2 と Ubuntu

WSL 本体と Ubuntu（ディストリビューション）は別々に入る。`wsl --install` だけでは Ubuntu が入らないことがあるので、名前を指定して入れる。

1. PowerShell を「管理者として実行」で開き、WSL と Ubuntu を入れる

```powershell
wsl --install
wsl --install -d Ubuntu
```

2. 再起動を求められたら再起動する
3. 初期設定で Ubuntu のユーザー名とパスワードを決める（今回は `kmc_2`）。パスワードは入力しても表示されない。`sudo` の実行で使うので忘れない
4. 最後の「platform metrics collection」の質問は、`y`（匿名の利用情報を送る）か `n`（送らない）を入力して Enter。どちらでも開発には影響しない
5. 確認する

```powershell
wsl -l -v
```

`Ubuntu` の行が出て、VERSION が `2` なら完了。

**Ubuntu の画面の開き方**：スタートメニューで「Ubuntu」を検索するか、PowerShell で `wsl` と打つ。行の頭が `kmc_2@gamepc:~$` なら Ubuntu、`PS C:\...>` なら PowerShell。

## 手順2：Docker Desktop

Docker Desktop は Windows 側に入れる。Ubuntu には Docker を入れず、WSL integration で Ubuntu から使えるようにする。個人利用なら無料（従業員250人以上、または年間売上1,000万ドル以上の会社での業務利用は有料）。

1. [docker.com](https://www.docker.com/ja-jp/get-started/) から「Windows 版のダウンロード – AMD64」を選ぶ（Intel・AMD の CPU の PC。ARM64 は Snapdragon などの PC 用、Linux 版は使わない）
2. インストーラーの Configuration 画面で次のように選ぶ
    - Per-user installation (Recommended)：そのまま
    - その下の選択肢：**WSL 2**（初期値の Docker VMM から切り替える）
3. 起動時のサインインは飛ばしてよい。Docker アカウントは、イメージを Docker Hub に公開するときだけ必要
4. Settings（右上の歯車）で次の2つを確認し、**Apply** を押す
    - General → Choose Virtual Machine Manager (VMM) が **WSL 2**
    - WSL integration → **Ubuntu** がオン
5. Ubuntu を開き直して確認する

```bash
docker run hello-world
```

「Hello from Docker!」と出れば完了。左下に「Engine running」と出ていれば、Docker は起動している。

**画面は英語のみ**：Docker Desktop には画面の言語を変える設定がない。使うのは上記の設定くらいで、普段は Ubuntu からコマンドで操作する。

## 手順3：VS Code

1. Windows 側に VS Code を入れる
2. 拡張機能「**WSL**」（Microsoft）と「**Go**」を追加する
3. Ubuntu のフォルダで `code .` と打つと、そのフォルダを VS Code で開ける。左下に「WSL: Ubuntu」と出ていれば正しく開けている

**F5 で実行・デバッグする**

Ctrl + Shift + P →「Go: Install/Update Tools」で `dlv` を入れ、リポジトリ直下に `.vscode/launch.json` を置く。

```json
{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "API を実行",
      "type": "go",
      "request": "launch",
      "mode": "auto",
      "program": "${workspaceFolder}/backend/cmd/api"
    }
  ]
}
```

F5 でデバッグ実行、Ctrl + F5 でデバッグなしで実行、F9 でブレークポイント。出力は「デバッグ コンソール」タブに出る。

## 手順4：Ubuntu に開発ツールを入れる

ここから先は、すべて Ubuntu の画面で実行する。

**build-essential（make・gcc）**

```bash
sudo apt update && sudo apt upgrade -y
sudo apt install -y build-essential
```

**Go**

[go.dev/dl](https://go.dev/dl/) の「Stable versions」でいちばん新しい番号を確認して、1行目を書き換える。末尾に `rc1` や `beta1` が付いたものはテスト版なので選ばない。

```bash
GO_VERSION=1.27.4
curl -LO https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz
sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf go${GO_VERSION}.linux-amd64.tar.gz
rm go${GO_VERSION}.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin:$HOME/go/bin' >> ~/.bashrc
source ~/.bashrc
go version
```

**nvm と Node.js**

nvm を入れてから、nvm で Node.js を入れる。2段階になっているので、順番に注意。バージョン番号は [nvm の GitHub](https://github.com/nvm-sh/nvm) の README で最新を確認する。

```bash
curl -o- https://raw.githubusercontent.com/nvm-sh/nvm/v0.40.8/install.sh | bash
```

Ubuntu の画面を開き直してから、次を実行する。

```bash
nvm install --lts
node -v
npm -v
```

`sudo apt install nodejs` は使わない。古いバージョンが入り、Next.js の最新版が動かないことがある。

## 手順5：Git と GitHub

既存の GitHub アカウントをそのまま使う。SSH 鍵は PC（環境）ごとに作り、同じアカウントにいくつでも登録できる。

**git の設定**

```bash
git config --global user.name "GitHubのユーザー名"
git config --global user.email "GitHubに登録したメールアドレス"
git config --global init.defaultBranch main
```

メールアドレスは公開リポジトリのコミット履歴から誰でも見られる。公開したくなければ、GitHub の Settings → Emails にある `@users.noreply.github.com` のアドレスを最初のコミット前に設定する。

**SSH 鍵を作る**

```bash
ssh-keygen -t ed25519 -C "GitHubに登録したメールアドレス"
cat ~/.ssh/id_ed25519.pub
```

質問は3回とも Enter で進めてよい。`~/.ssh/` にできる2つのファイルのうち、GitHub に登録するのは `.pub` の公開鍵だけ。`.pub` の付かない秘密鍵はどこにも貼らない。

**GitHub に登録する**

1. `ssh-ed25519` から始まる1行を、まるごとコピーする
2. GitHub の右上のアイコン → Settings → SSH and GPG keys → New SSH key を開く
3. Title に `gamepc-wsl` など分かる名前を入れ、Key に貼り付けて Add SSH key を押す
4. 接続を確認する

```bash
ssh -T git@github.com
```

初回は `yes` と入力する。表示される GitHub の指紋が `SHA256:+DiY3wvvV6TuJJhbpZisF/zLDA0zPMSvHdkr4UvCOqU` なら本物。`Hi ユーザー名! You've successfully authenticated` と出れば完了。

**リポジトリを取ってくる**

```bash
mkdir -p ~/projects && cd ~/projects
git clone git@github.com:kamatyan1226-sketch/attendance-system.git
cd attendance-system
code .
```

## 手順6：Claude Code（任意）

Pro 以上のプランなら、Ubuntu の中で Claude Code を使える。

```bash
curl -fsSL https://claude.ai/install.sh | bash
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc
claude --version
```

プロジェクトのフォルダで `claude` を起動し、「Claude account with subscription」でログインする。返事を日本語にするには、`~/.claude/settings.json` に `"language": "japanese"` を入れる。勉強中は Shift + Tab で plan mode に切り替えておくと、ファイルを書き換えずにレビューだけしてくれる。

## よく使うコマンド

どれも Ubuntu のターミナルで、`compose.yaml` があるフォルダ（`~/projects/attendance-system`）で実行する。

**Docker Compose**

| コマンド | やること |
| --- | --- |
| `docker compose up -d` | コンテナを裏で起動する。初回はイメージをダウンロードする |
| `docker compose ps` | コンテナの状態を見る（STATUS が Up なら動いている） |
| `docker compose logs db` | db コンテナのログを見る。`-f` を付けると流れ続ける（Ctrl + C で終了） |
| `docker compose exec db psql -U postgres -d attendance` | db コンテナの中の psql で DB に接続する |
| `docker compose stop` | コンテナを止める（データは残る） |
| `docker compose down` | コンテナを消す（ボリュームのデータは残る） |
| `docker compose down -v` | コンテナとボリュームを消す。**DB のデータも消える**ので、作り直したいときだけ使う |

初回の起動直後は、PostgreSQL の初期化に数秒かかる。`docker compose logs db` に `database system is ready to accept connections` が出てから接続する。

**psql の中で使うコマンド**

| コマンド | やること |
| --- | --- |
| `SELECT version();` | PostgreSQL のバージョンを表示する |
| `\l` | データベースの一覧 |
| `\dt` | テーブルの一覧 |
| `\d テーブル名` | テーブルのカラムと制約 |
| `\q` | psql を終了する |

SQL の文は最後に `;` が必要。`\` で始まる psql のコマンドには不要。

**Go**

| コマンド | やること | C# でいうと |
| --- | --- | --- |
| `go build ./...` | コンパイルが通るか確認する（成功時は何も表示しない） | ビルド |
| `go vet ./...` | 怪しい書き方がないか調べる（成功時は何も表示しない） | コード分析の警告 |
| `go run ./cmd/api` | コンパイルして実行する | 実行（F5） |
| `go test ./...` | テストを実行する | テストの実行 |

## つまずいたところと対処

今回の構築で実際に出たエラーと、その対処。

| 出たメッセージ | 原因 | 対処 |
| --- | --- | --- |
| 「インストールされているディストリビューションはありません」 | WSL 本体だけ入り、Ubuntu が入っていない | `wsl --install -d Ubuntu` |
| 「ディストリビューション "Ubuntu" の OOBE コマンドの完了を待機しています」 | Ubuntu の初期設定（ユーザー作成）が別のウィンドウで入力待ちになっていた | 初期設定が動いているウィンドウ（今回は `wsl --install -d Ubuntu` を実行した PowerShell）を探して最後まで入力する |
| Docker の登録で「Failed to complete hCaptcha verification」 | ロボット判定のチェックが通らなかった | アカウントは作らず、サインインを飛ばして使う |
| `docker run` で「permission denied while trying to connect to the docker API」 | WSL integration の設定が、開いていた Ubuntu に反映されていなかった | PowerShell で `wsl --shutdown` を実行して Ubuntu を開き直す。直らなければ `sudo usermod -aG docker $USER` のあとでもう一度開き直す |
| `nvm` で「Command 'nvm' not found」 | nvm のインストールスクリプトをまだ実行していなかった | nvm を入れて、Ubuntu を開き直してから `nvm install --lts` |
| `go --version` で「flag provided but not defined: -version」 | Go は `--version` に対応していない | `go version` で確認する（エラーではない） |
| `ssh -T git@github.com` で「Permission denied (publickey)」 | 公開鍵を GitHub にまだ登録していなかった | GitHub に `.pub` の中身を登録してから、もう一度実行する |
| `git clone` で「Repository not found」 | GitHub のユーザー名が違っていた（正しくは `kamatyan1226-sketch`） | URL のユーザー名を直す |
| VS Code で「ホスト wsl.localhost は許可されているホストのリストにありませんでした」 | VS Code に拡張機能「WSL」が入っていなかった | キャンセルして、Microsoft の「WSL」を入れる。Ctrl + Shift + P →「WSL: Connect to WSL in New Window」で開く |
| `psql` で「connection to server on socket ... failed: No such file or directory」 | `docker compose up -d` の直後で、PostgreSQL の初期化がまだ終わっていなかった | 数秒待ってから接続し直す。`docker compose logs db` で準備できたか確かめられる |
| `claude --version` で「claude: command not found」 | `~/.local/bin` が PATH に入っていなかった | `echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc` のあと `source ~/.bashrc` |
| `git commit` で入力画面（COMMIT_EDITMSG）が開いた | `-m` を付けずにコミットした | メッセージを書いてコミットするか、空のまま閉じて中止する。普段は `git commit -m "メッセージ"` を使う |

**容量の目安**：全部で 10GB 前後。余裕を見て 20〜30GB の空きがあるとよい。WSL と Docker のデータは自動では小さくならないので、気になったら `docker system prune` で使っていないイメージやキャッシュを消す。
