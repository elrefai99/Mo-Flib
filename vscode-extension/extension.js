'use strict';

const vscode = require('vscode');
const net = require('net');
const path = require('path');
const fs = require('fs');
const { spawn } = require('child_process');

const PIPE = '\\\\.\\pipe\\MoFilbBackend-v1';
const MIME = 'application/vnd.mo-filb.project';
const PROJECT_GROUP = 'code.exe';

class ProjectItem extends vscode.TreeItem {
  constructor(project) {
    super(project.name || `Project ${project.hwnd}`, vscode.TreeItemCollapsibleState.None);
    this.project = project;
    this.id = project.hwnd;
    this.description = project.active ? 'Active' : undefined;
    this.contextValue = 'project';
    this.iconPath = new vscode.ThemeIcon(project.active ? 'window' : 'code');
    this.tooltip = `${project.name}\n${project.hwnd}`;
    this.command = { command: 'moFilb.activate', title: 'Activate Project', arguments: [this] };
  }
}

class Backend {
  constructor(context) {
    this.context = context;
    this.child = null;
  }

  binary() {
    const configured = vscode.workspace.getConfiguration('moFilb').get('backendPath');
    const candidate = configured && configured.replace('${extensionPath}', this.context.extensionPath);
    return candidate && fs.existsSync(candidate) ? candidate : null;
  }

  async request(action, fields = {}) {
    const id = `${Date.now()}-${Math.random().toString(16).slice(2)}`;
    const payload = JSON.stringify({ id, action, ...fields }) + '\n';
    try {
      return this.checked(await this.exchange(payload, id));
    } catch (firstError) {
      if (firstError.backendResponse) throw firstError;
      if (!this.child || this.child.exitCode !== null) this.start();
      try {
        return this.checked(await this.connectRetry(payload, id));
      } catch (retryError) {
        if (retryError.backendResponse) throw retryError;
        throw new Error(firstError.message);
      }
    }
  }

  checked(response) {
    if (!response.ok) {
      const error = new Error(response.error || 'Backend rejected request');
      error.backendResponse = true;
      throw error;
    }
    return response;
  }

  start() {
    const executable = this.binary();
    if (!executable) throw new Error('Backend executable missing. Install tabby.exe beside extension or in its bin folder.');
    this.child = spawn(executable, [], { windowsHide: true, stdio: 'ignore', detached: false });
    this.child.on('error', () => { this.child = null; });
    this.child.on('exit', () => { this.child = null; });
  }

  async connectRetry(payload, id) {
    let error;
    for (let attempt = 0; attempt < 20; attempt++) {
      try { return await this.exchange(payload, id); } catch (err) { error = err; }
      await new Promise(resolve => setTimeout(resolve, 100));
    }
    throw error;
  }

  exchange(payload, id) {
    return new Promise((resolve, reject) => {
      const socket = net.createConnection(PIPE);
      let data = '';
      let settled = false;
      const finish = (err, result) => {
        if (settled) return;
        settled = true;
        socket.destroy();
        if (err) reject(err); else resolve(result);
      };
      socket.setTimeout(5000, () => finish(new Error('Backend request timed out')));
      socket.on('connect', () => socket.write(payload));
      socket.on('data', chunk => {
        data += chunk.toString('utf8');
        if (data.length > 65536) return finish(new Error('Backend response too large'));
        const newline = data.indexOf('\n');
        if (newline < 0) return;
        try {
          const response = JSON.parse(data.slice(0, newline));
          if (response.id !== id) return finish(new Error('Backend response correlation mismatch'));
          finish(null, response);
        } catch (err) { finish(new Error(`Invalid backend response: ${err.message}`)); }
      });
      socket.on('error', err => finish(err));
      socket.on('end', () => { if (!settled) finish(new Error('Backend closed connection without response')); });
    });
  }
}

class ProjectsProvider {
  constructor(backend) {
    this.backend = backend;
    this.emitter = new vscode.EventEmitter();
    this.onDidChangeTreeData = this.emitter.event;
    this.projects = [];
    this.error = null;
    this.visible = false;
    this.timer = setInterval(() => { if (this.visible) this.refresh(); }, 3000);
  }

  getTreeItem(item) { return item; }
  getChildren() {
    if (this.error) return [this.errorItem()];
    return this.projects.map(project => new ProjectItem(project));
  }
  errorItem() {
    const item = new vscode.TreeItem(this.error, vscode.TreeItemCollapsibleState.None);
    item.iconPath = new vscode.ThemeIcon('warning');
    item.command = { command: 'moFilb.refresh', title: 'Retry' };
    return item;
  }
  async refresh() {
    try {
      const response = await this.backend.request('list');
      this.projects = (response.projects || []).filter(project => project.group === PROJECT_GROUP);
      this.error = null;
    } catch (err) { this.error = err.message; }
    this.emitter.fire();
  }
  dispose() { clearInterval(this.timer); this.emitter.dispose(); }
}

class ProjectDnD {
  constructor(provider, backend) { this.provider = provider; this.backend = backend; this.dropMimeTypes = [MIME]; this.dragMimeTypes = [MIME]; }
  handleDrag(source, transfer) { transfer.set(MIME, new vscode.DataTransferItem(source.map(item => item.project))); }
  async handleDrop(target, transfer) {
    const moving = transfer.get(MIME)?.value;
    if (!Array.isArray(moving) || !moving.length) return;
    const targetProject = target && target.project;
    const project = moving[0];
    const members = this.provider.projects.filter(item => item.group === project.group).sort((a, b) => a.order - b.order);
    if (moving.some(item => item.group !== project.group) || (targetProject && targetProject.group !== project.group)) return;
    const ids = members.map(item => item.hwnd);
    const movingIDs = moving.map(item => item.hwnd);
    if (new Set(movingIDs).size !== movingIDs.length || movingIDs.some(id => !ids.includes(id))) return;
    const targetIndex = targetProject ? ids.indexOf(targetProject.hwnd) : ids.length;
    if (targetIndex < 0 || movingIDs.includes(targetProject?.hwnd)) return;
    const reordered = ids.filter(id => !movingIDs.includes(id));
    const insertIndex = targetProject
      ? ids.slice(0, targetIndex).filter(id => !movingIDs.includes(id)).length
      : reordered.length;
    reordered.splice(insertIndex, 0, ...movingIDs);
    if (ids.every((id, index) => id === reordered[index])) return;
    try { await this.backend.request('reorder', { group: project.group, hwnds: reordered }); await this.provider.refresh(); }
    catch (err) { vscode.window.showErrorMessage(`Mo-Filb: ${err.message}`); }
  }
}

function activate(context) {
  const backend = new Backend(context);
  const provider = new ProjectsProvider(backend);
  const tree = vscode.window.createTreeView('moFilb.projects', { treeDataProvider: provider, dragAndDropController: new ProjectDnD(provider, backend), showCollapseAll: false });
  tree.onDidChangeVisibility(event => { provider.visible = event.visible; if (event.visible) provider.refresh(); });
  const run = async (action, item) => {
    if (!item || !item.project) return;
    try { await backend.request(action, { hwnd: item.project.hwnd }); await provider.refresh(); }
    catch (err) { vscode.window.showErrorMessage(`Mo-Filb: ${err.message}`); }
  };
  context.subscriptions.push(provider, tree,
    vscode.commands.registerCommand('moFilb.refresh', () => provider.refresh()),
    vscode.commands.registerCommand('moFilb.activate', item => run('activate', item)),
    vscode.commands.registerCommand('moFilb.close', item => run('close', item)),
    vscode.commands.registerCommand('moFilb.detach', item => run('detach', item)));
  provider.refresh();
}

function deactivate() {}

module.exports = { activate, deactivate };
