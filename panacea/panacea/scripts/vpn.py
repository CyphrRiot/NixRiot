#!/usr/bin/env python3
"""Discover NetworkManager VPN profiles and report their connection state."""
import datetime, json, os, pathlib, shlex, shutil, subprocess, sys, urllib.request

def nm(*args):
    return subprocess.run(['nmcli', *args], text=True, capture_output=True, timeout=15, check=True).stdout

def profiles():
    result=[]
    if not shutil.which('nmcli'): return result
    try:
        ids=nm('-g','UUID','connection','show').splitlines()
        active=set(nm('-g','UUID','connection','show','--active').splitlines())
    except subprocess.SubprocessError:
        return result
    for uid in ids:
        try:
            lines=nm('-g','connection.id,connection.type','connection','show','uuid',uid).splitlines()
            if len(lines)>=2 and lines[1] in ('vpn','wireguard'):
                result.append({'id':uid,'name':lines[0],'active':uid in active})
        except subprocess.SubprocessError: pass
    return result

def tunnel_active():
    if not shutil.which('ip'): return False
    try:
        proc = subprocess.run(['ip', '-j', '-d', 'link', 'show', 'up'], text=True, capture_output=True, timeout=3, check=True)
        for link in json.loads(proc.stdout):
            name = str(link.get('ifname','')).lower()
            kind = str(link.get('linkinfo', {}).get('info_kind', '')).lower()
            if kind in ('tun', 'wireguard', 'ppp') or name.startswith(('tun','tap','utun','ppp','wg','proton','mullvad','tailscale','warp','nordlynx','amnezia','awgtun')):
                return True
    except (OSError, ValueError, subprocess.SubprocessError): pass
    return False

def mullvad_state():
    if not shutil.which('mullvad'): return None
    try:
        proc = subprocess.run(['mullvad', 'status'], text=True, capture_output=True, timeout=10)
    except (OSError, subprocess.SubprocessError):
        return None
    out = proc.stdout.casefold()
    if 'disconnected' in out or 'blocked' in out: return 'disconnected'
    if 'connecting' in out or 'disconnecting' in out: return 'busy'
    if 'connected' in out: return 'connected'
    return None

def mullvad_out(*args):
    proc = subprocess.run(['mullvad', *args], text=True, capture_output=True, timeout=10)
    return (proc.stdout or '').strip()

def mullvad_info():
    if not shutil.which('mullvad'):
        return {'available': False}
    status = mullvad_out('status')
    low = status.casefold()
    state = 'connected' if low.startswith('connected') else 'busy' if ('connecting' in low or 'disconnecting' in low) else 'disconnected'
    relay = ''
    location = ''
    for line in status.splitlines():
        s = line.strip()
        if s.startswith('Relay:'): relay = s.split(':', 1)[1].strip()
        if s.startswith('Visible location:'): location = s.split(':', 1)[1].split('. IPv4', 1)[0].strip()
    ac = 'on' in mullvad_out('auto-connect', 'get').casefold()
    lock = mullvad_out('lockdown-mode', 'get').casefold().endswith('on')
    lan = 'allow' in mullvad_out('lan', 'get').casefold()
    account = ''
    expiry = ''
    acc = mullvad_out('account', 'get')
    for line in acc.splitlines():
        s = line.strip()
        if s.lower().startswith('mullvad account:'):
            account = s.split(':', 1)[1].strip()
        elif s.lower().startswith('expires at:'):
            expiry = s.split(':', 1)[1].strip()
        elif 'not logged in' in s.lower() or 'no account' in s.lower():
            account = ''
    constraint_country = ''
    constraint_city = ''
    for line in mullvad_out('relay', 'get').splitlines():
        s = line.strip()
        if not s.startswith('Location:'):
            continue
        val = s.split(':', 1)[1].strip()
        parts = [p.strip() for p in val.split(',')]
        if parts and parts[0].startswith('city '):
            constraint_city = parts[0].split()[1]
            if len(parts) > 1:
                constraint_country = parts[1]
        elif parts and parts[0].startswith('country '):
            constraint_country = parts[0].split()[1]
        break
    digits = ''.join(ch for ch in account if ch.isdigit())
    masked = ''
    if len(digits) >= 4:
        masked = '•••• •••• •••• ' + digits[-4:]
    elif digits:
        masked = '••••'
    expired = False
    if account:
        low_acc = acc.lower()
        if 'no time left' in low_acc or 'expired' in low_acc:
            expired = True
        elif expiry and expiry.lower() != 'never':
            try:
                dt = datetime.datetime.fromisoformat(expiry.replace('Z', '+00:00'))
                if dt.tzinfo is None:
                    dt = dt.replace(tzinfo=datetime.timezone.utc)
                expired = dt <= datetime.datetime.now(datetime.timezone.utc)
            except ValueError:
                pass
    return {'available': True, 'state': state, 'relay': relay, 'location': location,
            'autoConnect': ac, 'lockdown': lock, 'lan': lan,
            'account': masked, 'expiry': expiry, 'expired': expired,
            'country': constraint_country, 'city': constraint_city}

def mullvad_relays():
    out = mullvad_out('relay', 'list')
    countries = []
    cur = None
    cur_city = None
    for line in out.splitlines():
        if not line.strip():
            continue
        if not line.startswith(('\t', ' ')):
            m = line.strip().rsplit(' (', 1)
            if len(m) == 2 and m[1].endswith(')'):
                cur = {'code': m[1][:-1], 'name': m[0], 'cities': []}
                countries.append(cur)
                cur_city = None
        elif line.startswith('\t') and not line.startswith('\t\t') and cur is not None:
            part = line.strip().split(' @ ', 1)[0]
            m = part.rsplit(' (', 1)
            if len(m) == 2 and m[1].endswith(')'):
                cur_city = {'code': m[1][:-1], 'name': m[0], 'hostnames': []}
                cur['cities'].append(cur_city)
        elif line.startswith('\t\t') and cur_city is not None:
            host = line.strip().split()[0]
            if '-wg-' in host or host.count('-') >= 3:
                cur_city['hostnames'].append(host)
    return {'countries': countries}

def mullvad_next_relay():
    info = mullvad_info()
    country = info.get('country') or ''
    city = info.get('city') or ''
    if not country or not city:
        return {'ok': False, 'error': 'No city constraint set'}
    data = mullvad_relays()
    hosts = []
    for c in data['countries']:
        if c['code'] != country:
            continue
        for ci in c['cities']:
            if ci['code'] == city:
                hosts = ci.get('hostnames', [])
    if not hosts:
        return {'ok': False, 'error': 'No relays found for the current city'}
    cur_host = info.get('relay') or ''
    idx = hosts.index(cur_host) if cur_host in hosts else -1
    nxt = hosts[(idx + 1) % len(hosts)]
    try:
        subprocess.run(['mullvad', 'relay', 'set', 'location', nxt],
                       text=True, capture_output=True, timeout=30, check=True)
        if info.get('state') == 'connected':
            subprocess.run(['mullvad', 'reconnect'],
                           text=True, capture_output=True, timeout=30, check=True)
    except subprocess.SubprocessError:
        return {'ok': False, 'error': 'Mullvad did not switch relay'}
    return {'ok': True, 'relay': nxt}

def main():
    op=sys.argv[1] if len(sys.argv)>1 else 'list'
    if op == 'mullvad-info':
        return mullvad_info()
    if op == 'mullvad-account':
        if not shutil.which('mullvad'):
            return {'account': ''}
        for line in mullvad_out('account', 'get').splitlines():
            if line.strip().lower().startswith('mullvad account:'):
                return {'account': line.split(':', 1)[1].strip()}
        return {'account': ''}
    if op == 'mullvad-relays':
        return mullvad_relays()
    if op == 'mullvad-next-relay':
        return mullvad_next_relay()
    if op in ('client-status', 'client-toggle'):
        client = pathlib.Path(sys.argv[2])
        stem = client.stem.casefold()
        if stem == 'happ':
            import happ_control
            return happ_control.public(happ_control.status()) if op == 'client-status' else happ_control.toggle()
        if 'mullvad' in stem:
            state = mullvad_state()
            if op == 'client-status':
                if state is None: state = 'connected' if tunnel_active() else 'disconnected'
                return {'clientState': state}
            if state == 'busy':
                return {'ok': False, 'error': 'Mullvad is changing state'}
            action = 'down' if state == 'connected' else 'up'
            try:
                subprocess.run(['mullvad', 'disconnect' if action == 'down' else 'connect'],
                               text=True, capture_output=True, timeout=30, check=True)
            except subprocess.SubprocessError:
                return {'ok': False, 'error': 'Mullvad did not change state'}
            return {'ok': True, 'clientState': mullvad_state() or 'unknown', 'action': action}
        raise ValueError('This VPN client has no direct-control adapter yet. Open its controls from VPN settings.')
    if op in ('up','down'):
        uid=sys.argv[2]
        if not any(p['id']==uid for p in profiles()): raise ValueError('VPN profile not found')
        nm('connection',op,'uuid',uid)
        return {'ok':True,'profiles':profiles(),'tunnelActive':tunnel_active()}
    if op=='geo':
        req=urllib.request.Request('https://ipwho.is/',headers={'User-Agent':'Panacea VPN indicator'})
        with urllib.request.urlopen(req,timeout=6) as response: data=json.load(response)
        if not data.get('success'): raise ValueError('Location unavailable')
        return {'country':str(data.get('country_code','')).upper(),
                'name':str(data.get('country','')),
                'city':str(data.get('city') or '')}
    apps=[]
    seen=set()
    locations=[pathlib.Path.home()/'.local/share/applications', pathlib.Path('/run/current-system/sw/share/applications'), pathlib.Path('/usr/local/share/applications'), pathlib.Path('/usr/share/applications')]
    for folder in locations:
        if not folder.is_dir(): continue
        for file in folder.glob('*.desktop'):
            try:
                data={}
                for line in file.read_text(errors='replace').splitlines():
                    if line.startswith('[') and line != '[Desktop Entry]': break
                    if '=' in line:
                        key,value=line.split('=',1)
                        if key in ('Name','Exec','Hidden','NoDisplay','TryExec','GenericName','Comment','Keywords','Categories'): data[key]=value
                name=data.get('Name','')
                searchable = ' '.join([file.stem, name, data.get('Exec',''), data.get('GenericName',''), data.get('Comment',''), data.get('Keywords','')]).casefold()
                names = ('vpn', 'happ', 'hiddify', 'nekoray', 'nekobox', 'v2ray', 'v2raya', 'qv2ray', 'clash', 'mihomo', 'sing-box', 'singbox', 'amnezia', 'wireguard', 'openconnect', 'openvpn', 'tailscale', 'zerotier', 'windscribe', 'mullvad', 'proton', 'nordvpn', 'outline', 'shadowsocks', 'surfshark', 'expressvpn', 'tunnelbear', 'ivpn', 'psiphon', 'browsec', 'forticlient', 'cisco anyconnect', 'pritunl', 'softether')
                if not any(token in searchable for token in names) or data.get('Hidden')=='true' or data.get('NoDisplay')=='true': continue
                argv=shlex.split(data.get('Exec',''))
                executable=data.get('TryExec') or (argv[0] if argv else '')
                if not executable or not shutil.which(executable): continue
                key=name.casefold()
                if 'mullvad' in key or 'mullvad' in file.stem.casefold(): continue
                if key not in seen:
                    seen.add(key); apps.append({'name':name,'desktop':str(file)})
            except (OSError, ValueError): pass
    if shutil.which('mullvad'):
        apps.append({'name':'Mullvad','desktop':'mullvad'})
    return {'profiles':profiles(),'apps':apps,'networkManager':bool(shutil.which('nmcli')),'tunnelActive':tunnel_active(),'mullvad':bool(shutil.which('mullvad'))}
try:
    _r = main()
    print(json.dumps(_r,ensure_ascii=False))
    if isinstance(_r,dict) and _r.get('error'):
        sys.exit(1)
except Exception as e:
    print(json.dumps({'error':str(e)},ensure_ascii=False))
    sys.exit(1)
