(function () {
  const presetsEl = document.getElementById('presets');
  const profilesEl = document.getElementById('profiles');
  const statusEl = document.getElementById('status');
  const refreshBtn = document.getElementById('refresh');

  function el(tag, cls, text) {
    const n = document.createElement(tag);
    if (cls) n.className = cls;
    if (text !== undefined) n.textContent = text;
    return n;
  }

  function badgeClass(status) {
    if (status === 'loaded' || status === 'active') return 'pill ok';
    if (status === 'excluded') return 'pill err';
    return 'pill warn';
  }

  function b64u(buf) {
    let s = '';
    for (const b of new Uint8Array(buf)) s += String.fromCharCode(b);
    return btoa(s).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
  }

  function unb64u(s) {
    return Uint8Array.from(atob(s.replace(/-/g, '+').replace(/_/g, '/')), (c) => c.charCodeAt(0));
  }

  function unhex(s) {
    return Uint8Array.from(s.match(/../g), (x) => parseInt(x, 16));
  }

  function assertionJSON(c) {
    return {
      id: c.id,
      rawId: b64u(c.rawId),
      type: c.type,
      response: {
        clientDataJSON: b64u(c.response.clientDataJSON),
        authenticatorData: b64u(c.response.authenticatorData),
        signature: b64u(c.response.signature),
        userHandle: c.response.userHandle ? b64u(c.response.userHandle) : null,
      },
    };
  }

  async function grantAllowanceWithPasskey(presetName, passkeyGroup, btn) {
    btn.disabled = true;
    statusEl.textContent = 'Preparing allowance for ' + presetName + '…';
    try {
      const prepRes = await fetch('/surface/allowances', {
        method: 'POST',
        cache: 'no-store',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ v: 1, action: 'prepare', preset: presetName, max_per_day: 10, valid_days: 30 }),
      });
      const prep = await prepRes.json();
      if (!prepRes.ok) {
        throw new Error(prep.reason || ('HTTP ' + prepRes.status));
      }
      const msg = new Uint8Array(90);
      msg.set(new TextEncoder().encode('world-approval/v1'), 0);
      msg.set(unhex(prep.digest), 18);
      msg.set(unhex(prep.challenge), 50);
      new DataView(msg.buffer).setBigUint64(82, BigInt(prep.expires_at));
      const hash = new Uint8Array(await crypto.subtle.digest('SHA-256', msg));

      statusEl.textContent = 'Waiting for passkey to grant allowance for ' + presetName + '…';
      const cred = await navigator.credentials.get({
        publicKey: {
          challenge: hash,
          rpId: location.hostname,
          allowCredentials: passkeyGroup.allow.map((a) => ({ type: 'public-key', id: unb64u(a) })),
          userVerification: 'required',
          timeout: 120000,
        },
      });
      statusEl.textContent = 'Recording standing allowance…';
      const grantRes = await fetch('/surface/allowances', {
        method: 'POST',
        cache: 'no-store',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ v: 1, action: 'grant', challenge: prep.challenge, webauthn: assertionJSON(cred) }),
      });
      const granted = await grantRes.json();
      if (!grantRes.ok) {
        throw new Error(granted.reason || ('HTTP ' + grantRes.status));
      }
      await load();
      statusEl.textContent = 'Granted standing allowance ' + granted.allowance_id + ' for ' + presetName + ' (' + granted.approved_by + ')';
    } catch (err) {
      statusEl.textContent = 'Allowance grant failed: ' + (err && err.message ? err.message : String(err));
      btn.disabled = false;
    }
  }

  async function revokeAllowance(allowanceId, presetName, btn) {
    btn.disabled = true;
    statusEl.textContent = 'Revoking allowance for ' + presetName + '…';
    try {
      const res = await fetch('/surface/allowances', {
        method: 'POST',
        cache: 'no-store',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ v: 1, action: 'revoke', id: allowanceId, reason: 'revoked from /surface/repos' }),
      });
      const data = await res.json();
      if (!res.ok) {
        throw new Error(data.reason || ('HTTP ' + res.status));
      }
      await load();
      statusEl.textContent = 'Revoked standing allowance ' + allowanceId + ' for ' + presetName;
    } catch (err) {
      statusEl.textContent = 'Allowance revoke failed: ' + (err && err.message ? err.message : String(err));
      btn.disabled = false;
    }
  }

  function renderPresets(presets, profileByName, allowanceByPreset, passkeyGroup) {
    presetsEl.textContent = '';
    if (!presets.length) {
      presetsEl.appendChild(el('div', 'status', 'No presets configured. Run ailang-worldd preset init ...'));
      return;
    }
    for (const p of presets) {
      const card = el('div', 'card');
      const top = el('div', 'row');
      top.appendChild(el('span', 'title', p.name));
      const pills = el('div', 'pills');
      if (p.agent) pills.appendChild(el('span', 'pill', p.agent));
      if (p.mode) pills.appendChild(el('span', 'pill', p.mode));
      const prof = p.profile ? profileByName.get(p.profile) : null;
      if (p.profile) {
        const st = prof ? prof.probe_status : 'missing';
        pills.appendChild(el('span', badgeClass(st), p.profile + ': ' + st));
      }
      const al = allowanceByPreset.get(p.name);
      if (al) {
        const exp = new Date(al.expires_at * 1000).toISOString().slice(0, 10);
        pills.appendChild(el('span', 'pill ok', 'allowance: ' + al.draws_today + '/' + al.max_per_day + ' today · exp ' + exp));
      }
      top.appendChild(pills);
      card.appendChild(top);

      if (p.error) {
        card.appendChild(el('div', 'pill err', p.error));
      } else {
        card.appendChild(el('div', 'meta', (p.repo || '') + (p.base ? ' · base ' + p.base : '') + ' · ' + p.grants_count + ' grants'));
        const alRow = el('div', 'row');
        if (al) {
          alRow.appendChild(el('div', 'meta', 'Standing allowance ' + al.allowance_id + ' · approved by ' + al.approved_by));
          const revBtn = el('button', '', 'Revoke allowance');
          revBtn.type = 'button';
          revBtn.addEventListener('click', () => { revokeAllowance(al.allowance_id, p.name, revBtn); });
          alRow.appendChild(revBtn);
        } else if (passkeyGroup) {
          alRow.appendChild(el('div', 'meta', 'No active standing allowance (max 10/day · 30d)'));
          const grantBtn = el('button', '', 'Grant allowance (Passkey)');
          grantBtn.type = 'button';
          grantBtn.addEventListener('click', () => { grantAllowanceWithPasskey(p.name, passkeyGroup, grantBtn); });
          alRow.appendChild(grantBtn);
        } else {
          alRow.appendChild(el('div', 'meta', 'No active standing allowance · enroll a passkey for this origin or run ailang-worldd allowance grant --preset ' + p.name));
        }
        card.appendChild(alRow);
        const cmdText = 'ailang-worldd episode start <ep> --preset ' + p.name + ' --task <file> --launch';
        const cmdRow = el('div', 'row');
        const cmdBox = el('div', 'cmd', cmdText);
        cmdBox.style.flex = '1';
        const copyBtn = el('button', '', 'Copy');
        copyBtn.type = 'button';
        copyBtn.addEventListener('click', () => {
          if (navigator.clipboard) navigator.clipboard.writeText(cmdText);
          copyBtn.textContent = 'Copied';
          setTimeout(() => { copyBtn.textContent = 'Copy'; }, 1200);
        });
        cmdRow.appendChild(cmdBox);
        cmdRow.appendChild(copyBtn);
        card.appendChild(cmdRow);
      }
      presetsEl.appendChild(card);
    }
  }

  function renderProfiles(profiles) {
    profilesEl.textContent = '';
    if (!profiles.length) {
      profilesEl.appendChild(el('div', 'status', 'No exec profiles configured. Run ailang-worldd profile init ...'));
      return;
    }
    for (const pr of profiles) {
      const card = el('div', 'card');
      const top = el('div', 'row');
      top.appendChild(el('span', 'title', pr.project));
      const pills = el('div', 'pills');
      pills.appendChild(el('span', badgeClass(pr.state), pr.state));
      pills.appendChild(el('span', badgeClass(pr.probe_status), pr.probe_status));
      top.appendChild(pills);
      card.appendChild(top);

      if (pr.error) {
        card.appendChild(el('div', 'pill err', pr.error));
      } else {
        card.appendChild(el('div', 'meta', 'root: ' + (pr.root || '.') + (pr.digest ? ' · ' + pr.digest.slice(0, 19) : '')));
        if (pr.commands && pr.commands.length) {
          const cmds = el('div', 'pills');
          for (const c of pr.commands) cmds.appendChild(el('span', 'pill', c));
          card.appendChild(cmds);
        }
      }
      if (pr.exclude_reason) {
        card.appendChild(el('div', 'meta', 'Excluded: ' + pr.exclude_reason));
      }
      profilesEl.appendChild(card);
    }
  }

  async function load() {
    statusEl.textContent = 'Loading…';
    try {
      const [presRes, profRes, alRes] = await Promise.all([
        fetch('/surface/presets.json', { cache: 'no-store' }),
        fetch('/surface/profiles.json', { cache: 'no-store' }),
        fetch('/surface/allowances.json', { cache: 'no-store' }),
      ]);
      if (!presRes.ok || !profRes.ok) {
        throw new Error('HTTP ' + presRes.status + '/' + profRes.status);
      }
      const [presData, profData] = await Promise.all([presRes.json(), profRes.json()]);
      const alData = alRes.ok ? await alRes.json() : { allowances: [], passkeys: [] };
      const profiles = profData.profiles || [];
      const presets = presData.presets || [];
      const allowances = alData.allowances || [];
      const passkeyGroup = (alData.passkeys || []).find((g) => g.origin === location.origin) || null;
      const byName = new Map();
      for (const pr of profiles) {
        if (pr.state === 'active') byName.set(pr.project, pr);
      }
      const allowanceByPreset = new Map();
      for (const a of allowances) {
        allowanceByPreset.set(a.preset_name, a);
      }
      renderPresets(presets, byName, allowanceByPreset, passkeyGroup);
      renderProfiles(profiles);
      statusEl.textContent = presets.length + ' presets · ' + allowances.length + ' active allowances · ' + profiles.length + ' profiles';
    } catch (err) {
      statusEl.textContent = 'Error: ' + err.message;
    }
  }

  refreshBtn.addEventListener('click', load);
  load();
})();
