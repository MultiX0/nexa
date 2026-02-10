package main

const LoginHTML = `<!DOCTYPE html>
<html lang="ar" dir="rtl">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>NEXA | Secure Auth</title>
    <link href="https://fonts.googleapis.com/css2?family=Outfit:wght@300;400;600;800&family=Cairo:wght@400;600;700;900&display=swap" rel="stylesheet">
    <link href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/6.4.0/css/all.min.css" rel="stylesheet">
    <style>
        :root {
            --primary: #6366f1;
            --secondary: #ec4899;
            --bg: #020617;
            --card-bg: rgba(15, 23, 42, 0.6);
            --border: rgba(255, 255, 255, 0.1);
            --text: #f8fafc;
        }
        body {
            font-family: 'Outfit', 'Cairo', sans-serif;
            background: var(--bg);
            background-image: 
                radial-gradient(at 0% 0%, rgba(99, 102, 241, 0.15) 0, transparent 50%),
                radial-gradient(at 100% 100%, rgba(236, 72, 153, 0.15) 0, transparent 50%);
            color: var(--text);
            display: flex;
            align-items: center;
            justify-content: center;
            height: 100vh;
            margin: 0;
            overflow: hidden;
        }
        .login-card {
            background: var(--card-bg);
            backdrop-filter: blur(20px);
            -webkit-backdrop-filter: blur(20px);
            padding: 3.5rem;
            border-radius: 40px;
            width: 100%;
            max-width: 450px;
            box-shadow: 0 40px 100px -20px rgba(0,0,0,0.5);
            border: 1px solid var(--border);
            text-align: center;
            animation: slideUp 0.8s cubic-bezier(0.16, 1, 0.3, 1);
        }
        @keyframes slideUp {
            from { opacity: 0; transform: translateY(40px); }
            to { opacity: 1; transform: translateY(0); }
        }
        h1 { 
            font-size: 3rem; 
            font-weight: 900; 
            margin-bottom: 2.5rem; 
            background: linear-gradient(to right, var(--primary), var(--secondary));
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
            letter-spacing: -2px;
        }
        .input-group { margin-bottom: 1.5rem; position: relative; }
        input {
            width: 100%;
            padding: 18px 25px;
            border-radius: 18px;
            border: 1px solid var(--border);
            background: rgba(0,0,0,0.3);
            color: white;
            font-family: inherit;
            font-size: 1rem;
            transition: all 0.3s;
        }
        input:focus { outline: none; border-color: var(--primary); box-shadow: 0 0 20px rgba(99, 102, 241, 0.2); }
        button {
            width: 100%;
            padding: 18px;
            border-radius: 18px;
            border: none;
            background: linear-gradient(135deg, var(--primary), var(--secondary));
            color: white;
            font-weight: 800;
            cursor: pointer;
            font-size: 1.15rem;
            font-family: inherit;
            transition: all 0.3s;
            margin-top: 1rem;
            box-shadow: 0 10px 20px -5px rgba(99, 102, 241, 0.4);
        }
        button:hover { transform: translateY(-3px); box-shadow: 0 20px 40px -10px rgba(99, 102, 241, 0.6); }
        .error-pill {
            background: rgba(239, 68, 68, 0.1);
            color: #ef4444;
            padding: 12px;
            border-radius: 14px;
            margin-bottom: 2rem;
            font-size: 0.9rem;
            font-weight: 600;
            border: 1px solid rgba(239, 68, 68, 0.2);
        }
        .meta-text { margin-top: 2rem; font-size: 0.8rem; color: #475569; letter-spacing: 1px; }
    </style>
</head>
<body>
    <div class="login-card">
        <h1>NEXA ID</h1>
        {{if .Error}}<div class="error-pill"><i class="fas fa-circle-exclamation"></i> {{.Error}}</div>{{end}}
        <form method="POST">
            <div class="input-group">
                <input type="text" name="user" placeholder="اسم المستخدم" required autocomplete="off">
            </div>
            <div class="input-group">
                <input type="password" name="pass" placeholder="كلمة المرور" required>
            </div>
            <button type="submit">دخول النظام المحمي</button>
        </form>
        <div class="meta-text">
            AUTHENTICATION V3.1 | NEXA ULTIMATE
        </div>
    </div>
</body>
</html>`

const LayoutHTML = `<!DOCTYPE html>
<html lang="ar" dir="rtl">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>NEXA | Admin Center</title>
    <link href="https://fonts.googleapis.com/css2?family=Outfit:wght@300;400;600;800&family=Cairo:wght@400;600;700;900&display=swap" rel="stylesheet">
    <link href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/6.4.0/css/all.min.css" rel="stylesheet">
    <style>
        :root {
            --primary: #6366f1;
            --secondary: #ec4899;
            --accent: #06b6d4;
            --bg: #020617;
            --sidebar-bg: rgba(15, 23, 42, 0.8);
            --card-bg: rgba(30, 41, 59, 0.5);
            --glass: rgba(255, 255, 255, 0.03);
            --border: rgba(255, 255, 255, 0.08);
            --text: #f1f5f9;
            --text-muted: #94a3b8;
        }

        * { box-sizing: border-box; margin: 0; padding: 0; }
        
        body {
            font-family: 'Outfit', 'Cairo', sans-serif;
            background-color: var(--bg);
            background-image: radial-gradient(at 0% 0%, rgba(99, 102, 241, 0.1) 0, transparent 50%);
            color: var(--text);
            display: flex;
            height: 100vh;
            overflow: hidden;
        }
        
        /* Sidebar */
        .sidebar {
            width: 300px;
            background: var(--sidebar-bg);
            backdrop-filter: blur(20px);
            border-left: 1px solid var(--border);
            display: flex;
            flex-direction: column;
            padding: 40px 25px;
            z-index: 100;
        }
        
        .logo { 
            font-size: 2rem; font-weight: 900; margin-bottom: 50px; 
            display: flex; align-items: center; gap: 15px;
            background: linear-gradient(to right, var(--primary), var(--secondary));
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
            letter-spacing: -1.5px;
        }

        .menu-label {
            color: var(--text-muted); font-size: 0.75rem; text-transform: uppercase; letter-spacing: 2px;
            margin-bottom: 15px; margin-right: 10px;
        }
        
        .menu-item {
            padding: 16px 20px;
            margin-bottom: 8px;
            border-radius: 16px;
            cursor: pointer;
            color: var(--text-muted);
            transition: all 0.3s;
            display: flex;
            align-items: center;
            gap: 15px;
            font-weight: 600;
            border: 1px solid transparent;
        }
        
        .menu-item:hover {
            color: var(--text);
            background: var(--glass);
            border-color: var(--border);
        }
        
        .menu-item.active {
            background: linear-gradient(135deg, var(--primary), var(--secondary));
            color: white;
            box-shadow: 0 10px 20px -5px rgba(99, 102, 241, 0.4);
        }
        
        .menu-item i { font-size: 1.25rem; }
        
        .user-profile {
            margin-top: auto;
            background: var(--glass);
            padding: 20px;
            border-radius: 20px;
            border: 1px solid var(--border);
            display: flex;
            align-items: center;
            gap: 12px;
        }
        
        .avatar {
            width: 45px; height: 45px; 
            background: linear-gradient(135deg, var(--primary), var(--secondary));
            border-radius: 14px; display: flex; align-items: center; justify-content: center; 
            font-weight: 900; color: white; border: 2px solid rgba(255,255,255,0.2);
        }

        /* Main Content */
        .main {
            flex: 1;
            padding: 60px;
            overflow-y: auto;
            position: relative;
        }
        
        .tab-content { display: none; animation: slideIn 0.6s cubic-bezier(0.16, 1, 0.3, 1); }
        .tab-content.active { display: block; }

        @keyframes slideIn {
            from { opacity: 0; transform: translateX(20px); }
            to { opacity: 1; transform: translateX(0); }
        }

        h1 { font-size: 2.5rem; font-weight: 900; margin-bottom: 40px; letter-spacing: -1px; }

        /* Dashboard Cards */
        .grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(280px, 1fr)); gap: 30px; margin-bottom: 40px; }
        .card {
            background: var(--card-bg);
            backdrop-filter: blur(10px);
            padding: 30px;
            border-radius: 32px;
            border: 1px solid var(--border);
            transition: all 0.3s;
        }

        .card:hover { border-color: var(--primary); transform: translateY(-5px); }

        .card h3 { color: var(--text-muted); margin-bottom: 12px; font-size: 0.85rem; text-transform: uppercase; letter-spacing: 1.5px; }
        .card .value { font-size: 2.75rem; font-weight: 900; }

        /* Terminal */
        .terminal {
            background: #000;
            border-radius: 24px;
            padding: 25px;
            font-family: 'JetBrains Mono', 'Courier New', monospace;
            min-height: 500px;
            border: 1px solid var(--border);
            display: flex;
            flex-direction: column;
            box-shadow: 0 40px 100px -30px rgba(0,0,0,0.7);
        }
        
        .output { 
            flex: 1; overflow-y: auto; margin-bottom: 25px; color: var(--accent); 
            font-size: 0.95rem; line-height: 1.6; white-space: pre-wrap; 
        }
        
        .input-line { display: flex; gap: 15px; align-items: center; padding-top: 15px; border-top: 1px solid #111; }
        .input-line input {
            background: transparent; border: none; color: white; width: 100%; font-family: inherit; font-size: 1.1rem;
        }
        .input-line input:focus { outline: none; }

        /* Table */
        table { width: 100%; border-collapse: separate; border-spacing: 0 10px; margin-top: 20px; }
        th { padding: 20px; text-align: right; color: var(--text-muted); font-size: 0.85rem; text-transform: uppercase; letter-spacing: 1.5px; }
        td { padding: 20px; background: rgba(255, 255, 255, 0.03); border: 1px solid transparent; }
        tr td:first-child { border-radius: 16px 0 0 16px; }
        tr td:last-child { border-radius: 0 16px 16px 0; }
        tr:hover td { background: rgba(255,255,255,0.06); border-color: var(--border); }

        .btn { 
            padding: 12px 24px; border-radius: 14px; border: none; cursor: pointer; 
            background: linear-gradient(135deg, var(--primary), var(--secondary)); 
            color: white; font-weight: 700; transition: all 0.3s;
        }
        .btn:hover { transform: scale(1.05); filter: brightness(1.2); }

        .btn-danger { background: rgba(239, 68, 68, 0.1); color: #ef4444; border: 1px solid rgba(239, 68, 68, 0.2); }
        .btn-danger:hover { background: #ef4444; color: white; }

        .status-badge {
            display: inline-flex; align-items: center; gap: 6px; padding: 6px 12px; border-radius: 10px; font-size: 0.8rem; font-weight: 700;
        }
        .status-active { background: rgba(34, 197, 94, 0.1); color: #22c55e; border: 1px solid rgba(34, 197, 94, 0.2); }

    </style>
</head>
<body>
    <div class="sidebar">
        <a href="/" class="logo" style="text-decoration: none;"><i class="fas fa-microchip"></i> NEXA HUB</a>
        
        <div class="menu-label">System</div>
        <div class="menu-item active" onclick="showTab('dashboard', this)"><i class="fas fa-columns"></i> لوحة التحكم</div>
        <div class="menu-item" onclick="window.location.href='/storage'"><i class="fas fa-folder-open"></i> إدارة الملفات</div>
        <div class="menu-item" onclick="window.location.href='/chat'"><i class="fas fa-comments"></i> التواصل الفوري</div>
        <div class="menu-item" onclick="showTab('terminal', this)"><i class="fas fa-terminal"></i> الطرفية الذكية</div>
        <div class="menu-item" onclick="showTab('network', this)"><i class="fas fa-diagram-project"></i> حالة الشبكة</div>
        
        {{if eq .Role "admin"}}
        <div style="margin-top: 30px;" class="menu-label">Management</div>
        <div class="menu-item" onclick="showTab('users', this)"><i class="fas fa-shield-halved"></i> إدارة الأمان</div>
        {{end}}
        
        <div class="user-profile">
            <div class="avatar">{{printf "%.1s" .Username}}</div>
            <div style="flex: 1;">
                <div style="font-weight:800; font-size: 0.95rem;">{{.Username}}</div>
                <div style="font-size:0.75rem; color:var(--text-muted); text-transform: uppercase; font-weight: 700;">{{.Role}}</div>
            </div>
            <a href="/logout" style="color:#ef4444; font-size: 1.2rem; transition: all 0.2s;" title="Logout"><i class="fas fa-power-off"></i></a>
        </div>
    </div>

    <div class="main">
        <!-- Dashboard -->
        <div id="dashboard" class="tab-content active">
            <h1>مركز العمليات (CORE)</h1>
            <div class="grid">
                <div class="card">
                    <h3>حالة المصفوفة</h3>
                    <div class="value" style="color:var(--accent)">ONLINE</div>
                    <div style="margin-top: 10px;" class="status-badge status-active"><i class="fas fa-check-circle"></i> جميع الأنظمة مستقرة</div>
                </div>
                <div class="card">
                    <h3>المستخدمين النشطين</h3>
                    <div class="value">{{.UserCount}}</div>
                    <div style="margin-top: 10px; color: var(--text-muted); font-size: 0.8rem;">تزايد بنسبة +12%</div>
                </div>
                <div class="card">
                    <h3>سجل العمليات</h3>
                    <div class="value">{{.LogCount}}</div>
                    <div style="margin-top: 10px; color: var(--text-muted); font-size: 0.8rem;">إجمالي الطلبات المعالجة</div>
                </div>
            </div>

            <div class="card" style="margin-top: 20px;">
                <h3 style="margin-bottom: 25px;">Blockchain Ledger Status</h3>
                <table>
                    <thead>
                        <tr><th>Hash Ident</th><th>Verification</th><th>Node</th><th>Status</th></tr>
                    </thead>
                    <tbody>
                        <tr><td>#8F3...A21</td><td><span style="color: var(--text-muted);">Just now</span></td><td>Node-A1</td><td style="color:var(--accent)">PROCESSED</td></tr>
                        <tr><td>#1B4...99C</td><td><span style="color: var(--text-muted);">3 mins ago</span></td><td>Node-A1</td><td style="color:var(--accent)">PROCESSED</td></tr>
                        <tr><td>#E55...F12</td><td><span style="color: var(--text-muted);">8 mins ago</span></td><td>Node-A2</td><td style="color:var(--accent)">PROCESSED</td></tr>
                    </tbody>
                </table>
            </div>
        </div>

        <!-- Terminal -->
        <div id="terminal" class="tab-content">
            <h1>محطة الأوامر v4.0</h1>
            <div class="terminal">
                <div class="output" id="termOutput">
[SYS] Nexa Adaptive Intelligence Core Connected...
[SES] User: {{.Username}} authenticated at session: {{.SystemStatus}}
[NET] Initializing encrypted pipe to node/localhost...

أدخل 'HELP' لعرض قائمة الأوامر المتاحة.
                </div>
                <div class="input-line">
                    <span style="color:var(--secondary)">➜</span>
                    <input type="text" id="termInput" placeholder="أدخل الأمر هنا (EXECUTE, ANALYZE, PING)..." autocomplete="off">
                </div>
            </div>
            <div style="margin-top:20px; display:flex; gap:20px; align-items:center; background: var(--glass); padding: 15px 25px; border-radius: 16px; border: 1px solid var(--border);">
                <label style="cursor:pointer; display:flex; gap:10px; align-items:center; font-weight: 700; font-size: 0.9rem;">
                    <input type="checkbox" id="useDNS" style="accent-color: var(--primary)"> تفعيل تحويل أسماء النطاق (DNS Resolver)
                </label>
                <div style="width: 1px; height: 20px; background: var(--border);"></div>
                <p style="font-size: 0.8rem; color: var(--text-muted);">استخدم .nexa للوصول إلى الخدمات المحلية</p>
            </div>
        </div>

        <!-- Network -->
        <div id="network" class="tab-content">
            <h1>خريطة الشبكة العصبية</h1>
            <div style="height:500px; background:var(--glass); border: 1px dashed var(--border); border-radius:32px; display:flex; align-items:center; justify-content:center;">
                <div style="text-align:center">
                    <i class="fas fa-circle-nodes" style="font-size:5rem; margin-bottom:30px; color:var(--primary); opacity: 0.5;"></i>
                    <h2 style="margin-bottom: 10px;">جاري رسم هيكلية الشبكة...</h2>
                    <p style="color: var(--text-muted);">تم اكتشاف عقدتين متصلتين عبر بروتوكول NEXA</p>
                </div>
            </div>
        </div>

        <!-- Users -->
        <div id="users" class="tab-content">
            <h1>إدارة البروتوكولات والأمان</h1>
            <div class="card">
                 <form action="/admin/users" method="POST" style="display:flex; gap:15px; margin-bottom:30px; background: rgba(0,0,0,0.2); padding: 25px; border-radius: 20px; border: 1px solid var(--border);">
                    <input type="hidden" name="action" value="add">
                    <input name="username" placeholder="اسم المستخدم الجديد" style="flex: 1; padding:15px; border-radius:12px; border:1px solid var(--border); background:#000; color:white;">
                    <input name="password" placeholder="كلمة المرور" type="password" style="flex: 1; padding:15px; border-radius:12px; border:1px solid var(--border); background:#000; color:white;">
                    <select name="role" style="padding:15px; border-radius:12px; border:1px solid var(--border); background:#000; color:white; min-width: 120px;">
                        <option value="user">User</option>
                        <option value="admin">Admin</option>
                    </select>
                    <button class="btn">إضافة مستخدم</button>
                </form>
                <table>
                    <thead>
                        <tr><th>اسم المستخدم</th><th>الدور الوظيفي</th><th>تاريخ النشاط</th><th>الإجراءات</th></tr>
                    </thead>
                    <tbody>
                        <tr>
                            <td><div style="display: flex; align-items: center; gap: 10px;"><i class="fas fa-user-shield" style="color: var(--primary)"></i> {{.Username}}</div></td>
                            <td><span class="status-badge status-active">{{.Role}}</span></td>
                            <td><span style="color: var(--text-muted);">نشط الآن</span></td>
                            <td>-</td>
                        </tr>
                    </tbody>
                </table>
            </div>
        </div>
    </div>

    <script>
        function showTab(id, el) {
            document.querySelectorAll('.tab-content').forEach(t => t.classList.remove('active'));
            document.getElementById(id).classList.add('active');
            document.querySelectorAll('.menu-item').forEach(m => m.classList.remove('active'));
            el.classList.add('active');
        }

        const termInput = document.getElementById('termInput');
        termInput.addEventListener('keydown', function(e) {
            if (e.key === 'Enter') {
                const cmd = this.value;
                if(!cmd) return;
                
                const output = document.getElementById('termOutput');
                output.innerHTML += '\n<span style="color:var(--text-muted);">➜ ' + cmd + '</span>';
                this.value = '';
                
                const useDNS = document.getElementById('useDNS').checked;

                fetch('/api/command', {
                    method: 'POST',
                    headers: {'Content-Type': 'application/x-www-form-urlencoded'},
                    body: 'cmd=' + encodeURIComponent(cmd) + '&dns=' + useDNS
                })
                .then(r => r.json())
                .then(data => {
                    const color = data.status === 'ERROR' ? '#ef4444' : '#06b6d4';
                    output.innerHTML += '\n<span style="color:'+color+'">' + data.result + '</span>';
                    output.scrollTop = output.scrollHeight;
                });
            }
        });
    </script>
</body>
</html>`
