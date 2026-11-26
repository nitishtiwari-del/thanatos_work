//! `remote_manager.py`: the unit's VPS fleet manager: listing nodes and
//! running the Ansible playbooks the toolbox carries.

use crate::py::arg::{Nargs, Outcome, Parser, SubCommand};
use crate::py::{fs, json, proc};
use crate::tools::{outln, tools_root};

const SSH_KEY_NAME: &str = "uksfta_vps";
const DEVOPS_USER: &str = "uksfta-admin";
const REMOTE_WORKSPACE: &str = "/opt/uksfta/workspace";

/// The toolbox's `remote/` folder, resolved as the original does.
fn remote_root() -> fs::PyPath {
    fs::PyPath::new(&tools_root()).resolve().join("remote")
}

/// `get_inventory`: the production nodes the toolbox knows about.
fn get_inventory() -> Vec<(String, json::Value)> {
    let inventory_path = remote_root().join("inventory").join("nodes.json");
    if !inventory_path.exists() {
        return Vec::new();
    }
    // The original treats an unreadable inventory as an empty one.
    let Ok(text) = fs::read_text(inventory_path.as_str()) else {
        return Vec::new();
    };
    let Ok(data) = json::loads(&text) else {
        return Vec::new();
    };
    match data
        .get("production_nodes")
        .and_then(|n| n.get("hosts"))
        .and_then(|h| h.as_object())
    {
        Some(hosts) => hosts.clone(),
        None => Vec::new(),
    }
}

/// `generate_managed_key`: the unit's managed SSH key, freshly made if absent.
pub fn generate_managed_key() -> fs::PyPath {
    let key_path = remote_root().join("keys").join(SSH_KEY_NAME);
    if !key_path.exists() {
        outln(&format!("🔑 Generating managed unit key: {SSH_KEY_NAME}"));
        // `check=True`: a failed key generation ends the run.
        match proc::run_inherit(
            &[
                "ssh-keygen",
                "-t",
                "ed25519",
                "-f",
                key_path.as_str(),
                "-N",
                "",
                "-C",
                "uksfta-devops-managed",
            ],
            None,
            false,
        ) {
            Ok(0) => {}
            _ => crate::tools::crash("ssh-keygen failed"),
        }
    }
    key_path
}

/// `is_node_provisioned`: whether the managed key can log in and answer.
fn is_node_provisioned(host: &str) -> bool {
    let key_path = remote_root().join("keys").join(SSH_KEY_NAME);
    if !key_path.exists() {
        return false;
    }
    let cmd = vec![
        "ssh".to_string(),
        "-o".to_string(),
        "ConnectTimeout=2".to_string(),
        "-o".to_string(),
        "BatchMode=yes".to_string(),
        "-i".to_string(),
        key_path.as_str().to_string(),
        format!("{DEVOPS_USER}@{host}"),
        "echo 'OK'".to_string(),
    ];
    let refs: Vec<&str> = cmd.iter().map(String::as_str).collect();
    match proc::run_capture(&refs, None, None, true) {
        Ok(output) => output.stdout.contains("OK"),
        // A missing `ssh` counts as unreachable, as the original's bare
        // `except` does.
        Err(_) => false,
    }
}

/// `run_ansible`: one playbook over the inventory.
fn run_ansible(
    playbook_name: &str,
    node: Option<&str>,
    extra_vars: Vec<(&str, String)>,
    dry_run: bool,
) -> bool {
    let hosts = get_inventory();
    if hosts.is_empty() {
        return false;
    }
    let playbook = remote_root().join("playbooks").join(playbook_name);
    let ini_path = "/tmp/uksfta_temp_inventory.ini";
    let managed_key_path = remote_root().join("keys").join(SSH_KEY_NAME).resolve();

    let mut ini = String::from("[production_nodes]\n");
    for (name, data) in &hosts {
        if name == "example_vps" {
            continue;
        }
        ini.push_str(&format!(
            "{} ansible_host={} ansible_user={} ansible_ssh_private_key_file={}\n",
            name,
            data.get("ansible_host").and_then(|v| v.as_str()).unwrap_or(""),
            data.get("ansible_user").and_then(|v| v.as_str()).unwrap_or(""),
            managed_key_path
        ));
    }
    if let Err(e) = fs::write_text(ini_path, &ini) {
        outln(&e.to_string());
        return false;
    }

    let mut ansible_cmd = vec![
        "ansible-playbook".to_string(),
        "-i".to_string(),
        ini_path.to_string(),
        playbook.as_str().to_string(),
    ];
    if let Some(node) = node {
        ansible_cmd.push("--limit".to_string());
        ansible_cmd.push(node.to_string());
    }
    if dry_run {
        ansible_cmd.push("--check".to_string());
    }
    if !extra_vars.is_empty() {
        let ev: Vec<String> = extra_vars.iter().map(|(k, v)| format!("{k}={v}")).collect();
        ansible_cmd.push("--extra-vars".to_string());
        ansible_cmd.push(ev.join(" "));
    }
    let refs: Vec<&str> = ansible_cmd.iter().map(String::as_str).collect();
    // `ansible-playbook` inherits this process's streams, and runs from the
    // toolbox with its own `ansible.cfg` in the environment.
    let mut cmd = std::process::Command::new(&refs[0]);
    cmd.args(&refs[1..]).current_dir(fs::PyPath::new(&tools_root()).resolve().as_str());
    cmd.env("ANSIBLE_CONFIG", remote_root().join("ansible.cfg").as_str());
    let ok = cmd
        .status()
        .map(|s| crate::py::proc::exit_code(s) == 0)
        .unwrap_or(false);
    // The inventory is a temporary file the original always cleans up.
    let _ = std::fs::remove_file(ini_path);
    ok
}

/// `cmd_list`: the nodes, and whether each answers.
fn cmd_list() {
    let hosts = get_inventory();
    if hosts.is_empty() {
        outln("❌ No nodes found.");
        return;
    }
    for (name, data) in &hosts {
        if name == "example_vps" {
            continue;
        }
        let host = data.get("ansible_host").and_then(|v| v.as_str()).unwrap_or("");
        let active = is_node_provisioned(host);
        let line = format!(
            "{} | {} | {}",
            crate::py::pynum::pad(name.to_string(), 20, true, ' '),
            crate::py::pynum::pad(host.to_string(), 20, true, ' '),
            if active { "OK" } else { "OFFLINE" }
        );
        outln(&line);
    }
}

/// The `[DRY-RUN]` suffix the command lines print, empty when not set.
fn dry_suffix(dry_run: bool) -> &'static str {
    if dry_run {
        "[DRY-RUN]"
    } else {
        ""
    }
}

/// The target a command prints: the node, or `all`.
fn target(node: Option<&str>) -> &str {
    node.unwrap_or("all")
}

/// `add_to_inventory`: records a node in the inventory file.
pub fn add_to_inventory(name: &str, host: &str, dry_run: bool) {
    let inventory_path = remote_root().join("inventory").join("nodes.json");
    let mut data = json::Value::obj(vec![(
        "production_nodes",
        json::Value::obj(vec![("hosts", json::Value::obj(vec![]))]),
    )]);
    if inventory_path.exists() {
        if let Ok(text) = fs::read_text(inventory_path.as_str()) {
            if let Ok(loaded) = json::loads(&text) {
                data = loaded;
            }
        }
    }
    let existing_name = data
        .get("production_nodes")
        .and_then(|n| n.get("hosts"))
        .and_then(|h| h.as_object())
        .and_then(|h| {
            h.iter()
                .find(|(_, d)| d.get("ansible_host").and_then(|v| v.as_str()) == Some(host))
                .map(|(n, _)| n.clone())
        });
    if dry_run {
        outln(&format!("Node: {name} ({host})"));
        return;
    }
    // The example entry leaves once a real node is recorded.
    data.remove_in("production_nodes", "hosts", "example_vps");
    if let Some(existing) = &existing_name {
        if existing != name {
            data.remove_in("production_nodes", "hosts", existing);
        }
    }
    data.set_host("production_nodes", "hosts", name, host, DEVOPS_USER);
    if let Err(e) = fs::write_text(inventory_path.as_str(), &json::dumps_indent(&data, 4)) {
        outln(&e.to_string());
        return;
    }
    outln(&format!("✅ Added {name} to inventory."));
}

/// `setup_node`: onboarding a VPS into the fleet.
pub fn setup_node(connection_str: &str, name: Option<&str>, dry_run: bool) {
    let _ = fs::makedirs(&remote_root().join("inventory").as_str());
    let _ = fs::makedirs(&remote_root().join("keys").as_str());
    let key_path = generate_managed_key();
    let pub_key_path = key_path.with_suffix(".pub").resolve();

    let (initial_user, host) = match connection_str.split_once('@') {
        Some((user, host)) => (user.to_string(), host.to_string()),
        None => ("root".to_string(), connection_str.to_string()),
    };
    let name = name.unwrap_or(&host).to_string();

    outln(&format!("\n🔍 Auditing state for {host}..."));
    if is_node_provisioned(&host) {
        outln("✨ Already provisioned.");
        add_to_inventory(&name, &host, dry_run);
        return;
    }

    outln(&format!("\n--- Phase 1: Access ({host}) ---"));
    if dry_run {
        outln(&format!("[DRY-RUN] Would run: ssh-copy-id {initial_user}@{host}"));
    } else {
        match proc::run_inherit(
            &["ssh-copy-id", "-o", "ConnectTimeout=10", &format!("{initial_user}@{host}")],
            None,
            false,
        ) {
            Ok(0) => {}
            _ => {
                outln("❌ Failed key copy.");
                return;
            }
        }
    }

    outln("\n--- Phase 2: Provisioning ---");
    let success = if dry_run {
        true
    } else {
        run_ansible(
            "setup_node.yml",
            None,
            vec![
                ("devops_user", DEVOPS_USER.to_string()),
                ("pub_key_path", pub_key_path.as_str().to_string()),
            ],
            false,
        )
    };
    if success {
        add_to_inventory(&name, &host, dry_run);
        outln(&format!("\n✨ Node {name} ready!"));
    } else {
        outln("❌ Failed.");
    }
}

/// `cmd_run`: delegate a workspace command to a node over SSH.
fn cmd_run(node: Option<&str>, no_sync: bool, dry_run: bool, remote_args: &[String]) {
    let hosts = get_inventory();
    let mut target_name = node.map(str::to_string);
    let known = |n: &str| hosts.iter().any(|(k, _)| k == n);
    if target_name.as_deref().map(|n| !known(n)).unwrap_or(true) {
        target_name = hosts
            .iter()
            .find(|(_, d)| {
                is_node_provisioned(d.get("ansible_host").and_then(|v| v.as_str()).unwrap_or(""))
            })
            .map(|(n, _)| n.clone());
        let Some(found) = target_name.clone() else {
            outln("❌ No nodes found.");
            return;
        };
        target_name = Some(found);
    }
    let target_name = target_name.unwrap_or_default();
    let target_data = hosts
        .iter()
        .find(|(k, _)| k == &target_name)
        .map(|(_, v)| v.clone())
        .unwrap_or(json::Value::Null);
    let host = target_data
        .get("ansible_host")
        .and_then(|v| v.as_str())
        .unwrap_or("")
        .to_string();
    let managed_key_path = remote_root().join("keys").join(SSH_KEY_NAME).resolve();

    if !no_sync {
        outln(&format!(
            "🔄 Syncing workspace to {target_name} {}...",
            dry_suffix(dry_run)
        ));
        let synced = run_ansible(
            "sync_workspace.yml",
            Some(&target_name),
            vec![("local_root", format!("{}/", fs::PyPath::new(&tools_root()).resolve()))],
            dry_run,
        );
        if !synced && !dry_run {
            outln("❌ Sync failed.");
            return;
        }
    }

    let toolkit_cmd = remote_args.join(" ");
    outln(&format!(
        "🖥️  Executing on {target_name}: {toolkit_cmd} {}",
        dry_suffix(dry_run)
    ));
    let remote_cmd = format!("cd {REMOTE_WORKSPACE} && python3 ./tools/workspace_manager.py {toolkit_cmd}");
    let ssh_cmd = vec![
        "ssh".to_string(),
        "-i".to_string(),
        managed_key_path.as_str().to_string(),
        format!("{DEVOPS_USER}@{host}"),
        remote_cmd,
    ];
    if dry_run {
        outln(&format!("[DRY-RUN] SSH: {}", ssh_cmd.join(" ")));
    } else {
        // A failed delegation is the original's own result to ignore.
        let refs: Vec<&str> = ssh_cmd.iter().map(String::as_str).collect();
        let _ = proc::run_inherit(&refs, None, false);
    }
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    let mut parser = Parser::new("remote_manager.py", Some("UKSFTA Remote Manager"), true);
    let action = parser.add_subparsers(Some("command"));

    let mut setup = Parser::new("", None, true);
    setup.add_positional("host", Nargs::One, None, None, None);
    setup.add_positional("name", Nargs::Optional, None, None, None);
    setup.add_store_true(&["--dry-run"], None);
    action.subparsers.push(SubCommand {
        name: "setup".to_string(),
        help: Some("Onboard VPS".to_string()),
        parser: setup,
    });

    for (name, help) in [
        ("list", "List nodes"),
        ("test", "Test connectivity"),
        ("monitor", "Check health"),
        ("sync-secrets", "Sync keys"),
        ("fetch-artifacts", "Fetch builds"),
    ] {
        let mut sub = Parser::new("", None, true);
        if name == "monitor" || name == "sync-secrets" || name == "fetch-artifacts" {
            sub.add_option(&["--node"], None, None, None, false);
        }
        action.subparsers.push(SubCommand {
            name: name.to_string(),
            help: Some(help.to_string()),
            parser: sub,
        });
    }

    let mut provision = Parser::new("", None, true);
    provision.add_option(&["--node"], None, None, None, false);
    provision.add_store_true(&["--dry-run"], None);
    action.subparsers.push(SubCommand {
        name: "provision".to_string(),
        help: Some("Install stack".to_string()),
        parser: provision,
    });

    let mut backup = Parser::new("", None, true);
    backup.add_positional(
        "action",
        Nargs::One,
        Some(vec!["setup".to_string(), "create".to_string(), "list".to_string()]),
        None,
        None,
    );
    backup.add_option(&["--node"], None, None, None, false);
    backup.add_option(&["--name"], None, None, Some("Archive name"), false);
    action.subparsers.push(SubCommand {
        name: "backup".to_string(),
        help: Some("Archive workspace".to_string()),
        parser: backup,
    });

    let mut run_cmd = Parser::new("", None, true);
    run_cmd.add_option(&["--node"], None, None, None, false);
    run_cmd.add_store_true(&["--no-sync"], None);
    run_cmd.add_store_true(&["--dry-run"], None);
    run_cmd.add_positional("remote_args", Nargs::Remainder, None, None, None);
    action.subparsers.push(SubCommand {
        name: "run".to_string(),
        help: Some("Delegate command".to_string()),
        parser: run_cmd,
    });

    let args = match parser.parse(argv) {
        Outcome::Parsed(a) => a,
        Outcome::Exit(code) => return code,
    };
    let command = args.str("command").unwrap_or("").to_string();
    let node = args.str("node").map(str::to_string);

    match command.as_str() {
        "setup" => {
            let host = args.str("host").unwrap_or("").to_string();
            let name = args.str("name").map(str::to_string);
            setup_node(&host, name.as_deref(), args.flag("dry_run"));
        }
        "list" => cmd_list(),
        "test" => {
            // The original calls a function it never defines, which stops the
            // run with a traceback.
            crate::tools::crash("NameError: name 'cmd_test' is not defined");
        }
        "monitor" | "sync-secrets" | "fetch-artifacts" => {
            // These three read a `dry_run` flag their subparser never
            // carries, which stops the run with a traceback.
            crate::tools::crash("AttributeError: 'Namespace' object has no attribute 'dry_run'");
        }
        "provision" => {
            outln(&format!(
                "🚀 Provisioning stack on: {} {}",
                target(node.as_deref()),
                dry_suffix(args.flag("dry_run"))
            ));
            run_ansible("provision.yml", node.as_deref(), Vec::new(), args.flag("dry_run"));
        }
        "backup" => {
            let action = args.str("action").unwrap_or("").to_string();
            let t = target(node.as_deref());
            match action.as_str() {
                "setup" => {
                    outln(&format!("📦 Initializing Borg Repository on: {t}"));
                    run_ansible(
                        "backup_ops.yml",
                        node.as_deref(),
                        vec![("operation", "setup".to_string())],
                        false,
                    );
                }
                "create" => {
                    let archive_name = match args.str("name") {
                        Some(n) => n.to_string(),
                        None => format!(
            "workspace_{}",
            crate::py::pytime::DateTime::now().strftime("%Y%m%d_%H%M%S")
        ),
                    };
                    outln(&format!("📦 Creating Deduplicated Archive: {archive_name} on {t}"));
                    run_ansible(
                        "backup_ops.yml",
                        node.as_deref(),
                        vec![
                            ("operation", "create".to_string()),
                            ("archive_name", archive_name),
                        ],
                        false,
                    );
                }
                "list" => {
                    outln(&format!("📂 Listing Archives on: {t}"));
                    run_ansible(
                        "backup_ops.yml",
                        node.as_deref(),
                        vec![("operation", "list".to_string())],
                        false,
                    );
                }
                _ => {}
            }
        }
        "run" => {
            let remote_args = args.list("remote_args");
            cmd_run(node.as_deref(), args.flag("no_sync"), args.flag("dry_run"), &remote_args);
        }
        _ => {
            print!("{}", parser.format_help());
        }
    }
    0
}
