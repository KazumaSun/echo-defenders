// TypeScript型定義
interface Player {
    x: number;
    y: number;
    hp: number;
    attack: number;
    range: number;
    level: number;
}

interface Enemy {
    x: number;
    y: number;
    hp: number;
    speed: number;
}

interface GameState {
    players: Player[];
    enemies: Enemy[];
    score: number;
    wave: number;
}

class Game {
    private canvas: HTMLCanvasElement;
    private ctx: CanvasRenderingContext2D;
    private ws: WebSocket | null = null;
    private gameState: GameState = {
        players: [],
        enemies: [],
        score: 0,
        wave: 1
    };
    private connectionStatus: HTMLElement;
    private scoreElement: HTMLElement;
    private waveElement: HTMLElement;

    constructor() {
        this.canvas = document.getElementById('gameCanvas') as HTMLCanvasElement;
        this.ctx = this.canvas.getContext('2d')!;
        this.connectionStatus = document.getElementById('status')!;
        this.scoreElement = document.getElementById('score')!;
        this.waveElement = document.getElementById('wave')!;

        this.setupEventListeners();
        this.connect();
        this.gameLoop();
    }

    private connect() {
        const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
        const wsUrl = `${protocol}//localhost:8080/ws`;
        
        this.ws = new WebSocket(wsUrl);

        this.ws.onopen = () => {
            console.log('WebSocket接続成功');
            this.connectionStatus.textContent = '接続済み';
            this.connectionStatus.className = 'connected';
        };

        this.ws.onmessage = (event) => {
            const state = JSON.parse(event.data) as GameState;
            this.gameState = state;
            this.updateUI();
        };

        this.ws.onerror = (error) => {
            console.error('WebSocketエラー:', error);
            this.connectionStatus.textContent = '接続エラー';
            this.connectionStatus.className = 'disconnected';
        };

        this.ws.onclose = () => {
            console.log('WebSocket切断');
            this.connectionStatus.textContent = '切断されました';
            this.connectionStatus.className = 'disconnected';
            // 再接続を試みる
            setTimeout(() => this.connect(), 3000);
        };
    }

    private setupEventListeners() {
        // キャンバスクリックでユニット配置
        this.canvas.addEventListener('click', (e) => {
            const rect = this.canvas.getBoundingClientRect();
            const x = e.clientX - rect.left;
            const y = e.clientY - rect.top;
            this.placeUnit(x, y);
        });

        // 敵生成ボタン
        const spawnButton = document.getElementById('spawnEnemy');
        spawnButton?.addEventListener('click', () => {
            this.spawnEnemy();
        });
    }

    private placeUnit(x: number, y: number) {
        if (this.ws?.readyState === WebSocket.OPEN) {
            this.ws.send(JSON.stringify({
                type: 'place_unit',
                x: x,
                y: y
            }));
        }
    }

    private spawnEnemy() {
        if (this.ws?.readyState === WebSocket.OPEN) {
            // ランダムな位置に敵を生成
            const x = Math.random() * this.canvas.width;
            const y = 50;
            this.ws.send(JSON.stringify({
                type: 'spawn_enemy',
                x: x,
                y: y
            }));
        }
    }

    private updateUI() {
        this.scoreElement.textContent = this.gameState.score.toString();
        this.waveElement.textContent = this.gameState.wave.toString();
    }

    private gameLoop = () => {
        this.render();
        requestAnimationFrame(this.gameLoop);
    }

    private render() {
        // 背景をクリア
        this.ctx.fillStyle = '#1a1a2e';
        this.ctx.fillRect(0, 0, this.canvas.width, this.canvas.height);

        // グリッド描画
        this.drawGrid();

        // プレイヤーユニット描画
        this.gameState.players.forEach(player => {
            this.drawPlayer(player);
        });

        // 敵描画
        this.gameState.enemies.forEach(enemy => {
            this.drawEnemy(enemy);
        });
    }

    private drawGrid() {
        this.ctx.strokeStyle = 'rgba(255, 255, 255, 0.1)';
        this.ctx.lineWidth = 1;

        // 縦線
        for (let x = 0; x < this.canvas.width; x += 50) {
            this.ctx.beginPath();
            this.ctx.moveTo(x, 0);
            this.ctx.lineTo(x, this.canvas.height);
            this.ctx.stroke();
        }

        // 横線
        for (let y = 0; y < this.canvas.height; y += 50) {
            this.ctx.beginPath();
            this.ctx.moveTo(0, y);
            this.ctx.lineTo(this.canvas.width, y);
            this.ctx.stroke();
        }
    }

    private drawPlayer(player: Player) {
        // ユニット本体
        this.ctx.fillStyle = '#00d4ff';
        this.ctx.beginPath();
        this.ctx.arc(player.x, player.y, 12, 0, Math.PI * 2);
        this.ctx.fill();

        // 攻撃範囲（半透明の円）
        this.ctx.strokeStyle = 'rgba(0, 212, 255, 0.3)';
        this.ctx.lineWidth = 2;
        this.ctx.beginPath();
        this.ctx.arc(player.x, player.y, player.range, 0, Math.PI * 2);
        this.ctx.stroke();

        // レベル表示
        this.ctx.fillStyle = 'white';
        this.ctx.font = 'bold 12px Arial';
        this.ctx.textAlign = 'center';
        this.ctx.fillText(player.level.toString(), player.x, player.y + 4);
    }

    private drawEnemy(enemy: Enemy) {
        // 敵本体
        this.ctx.fillStyle = '#ff4444';
        this.ctx.beginPath();
        this.ctx.arc(enemy.x, enemy.y, 10, 0, Math.PI * 2);
        this.ctx.fill();

        // HP バー
        const barWidth = 30;
        const barHeight = 4;
        const hpPercentage = Math.max(0, enemy.hp / 50); // 最大HP 50と仮定

        // 背景
        this.ctx.fillStyle = '#333';
        this.ctx.fillRect(enemy.x - barWidth / 2, enemy.y - 20, barWidth, barHeight);

        // HP
        this.ctx.fillStyle = '#4ade80';
        this.ctx.fillRect(enemy.x - barWidth / 2, enemy.y - 20, barWidth * hpPercentage, barHeight);
    }
}

// ゲーム開始
new Game();
