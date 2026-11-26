//! The remote manager: Ansible-driven provisioning of the unit's build nodes.

use std::fs as stdfs;
use std::path::{Path, PathBuf};
use std::process::Command;

use crate::py::argparse::{Nargs, Parser};
use crate::py::json::Json;
use crate::py::{fs, text};
use crate::{Error, Result};

const SSH_KEY_NAME: &str = "uksfta_vps";
const DEVOPS_USER: &str = "uksfta-admin";
const REMOTE_WORKSPACE: &str = "/opt/uksfta/workspace";

/// The toolbox root with symbolic links resolved.
fn tools_root() -> PathBuf {
    let root = crate::tools_root();
    stdfs::canonicalize(&root).unwrap_or(root)
}

fn remote_root() -> PathBuf {
    tools_root().join("remote")
}

/// The inventory of production nodes.
pub fn inventory_path() -> PathBuf {
    remote_root().join("inventory").join("nodes.json")
}

/// The directory holding the managed deploy key.
pub fn keys_dir() -> PathBuf {
    remote_root().join("keys")
}

/// The command that creates the managed deploy key.
pub fn managed_key_command(key_path: &Path) -> Vec<String> {
    vec![
        "ssh-keygen".to_string(),
        "-t".to_string(),
        "ed25519".to_string(),
        "-f".to_string(),
        fs::path_str(key_path),
        "-N".to_string(),
        String::new(),
        "-C".to_string(),
        "uksfta-devops-managed".to_string(),
    ]
}

/// Creates the directories the manager stores its state in.
fn ensure_dirs() -> Result<()> {
    stdfs::create_dir_all(keys_dir())?;
    stdfs::create_dir_all(remote_root().join("inventory"))?;
    Ok(())
}

/// The production nodes recorded in the inventory.
fn get_inventory() -> Vec<(String, Json)> {
    let path = inventory_path();
    if !fs::exists(&path) {
        return Vec::new();
    }
    let Ok(text) = fs::read_text(&path) else {
        return Vec::new();
    };
    crate::py::json::loads(&text)
        .ok()
        .and_then(|data| {
            data.get("production_nodes")
                .and_then(|n| n.get("hosts"))
                .and_then(|h| h.as_object())
                .cloned()
        })
        .unwrap_or_default()
}

/// Generates the managed deploy key when it is missing.
pub fn generate_managed_key(keys_dir: &Path) -> Result<PathBuf> {
    let key_path = keys_dir.join(SSH_KEY_NAME);
    if !fs::exists(&key_path) {
        println!("🔑 Generating managed unit key: {SSH_KEY_NAME}");
        let words = managed_key_command(&key_path);
        let status = Command::new(&words[0]).args(&words[1..]).status();
        match status {
            Ok(status) if status.success() => {}
            Ok(status) => {
                return Err(Error::Other(format!(
                    "Command '{}' returned non-zero exit status {}.",
                    text::repr_list(&managed_key_command(&key_path)),
                    status.code().unwrap_or(1)
                )))
            }
            Err(_) => {
                return Err(Error::Other(
                    "[Errno 2] No such file or directory: 'ssh-keygen'".to_string(),
                ))
            }
        }
    }
    Ok(key_path)
}

/// Checks whether the managed key already reaches a node.
fn is_node_provisioned(host: &str) -> bool {
    let key_path = keys_dir().join(SSH_KEY_NAME);
    if !fs::exists(&key_path) {
        return false;
    }
    Command::new("ssh")
        .args([
            "-o",
            "ConnectTimeout=2",
            "-o",
            "BatchMode=yes",
            "-i",
            &fs::path_str(&key_path),
            &format!("{DEVOPS_USER}@{host}"),
            "echo 'OK'",
        ])
        .output()
        .map(|out| String::from_utf8_lossy(&out.stdout).contains("OK"))
        .unwrap_or(false)
}

/// Runs an Ansible playbook against the inventory.
fn run_ansible(
    playbook_name: &str,
    node: Option<&str>,
    extra_vars: &[(&str, String)],
    dry_run: bool,
) -> Result<bool> {
    let hosts = get_inventory();
    if hosts.is_empty() {
        return Ok(false);
    }
    let playbook = remote_root().join("playbooks").join(playbook_name);
    let ini_path = Path::new("/tmp/uksfta_temp_inventory.ini");
    let managed_key = stdfs::canonicalize(keys_dir().join(SSH_KEY_NAME))
        .unwrap_or_else(|_| keys_dir().join(SSH_KEY_NAME));

    let mut ini = String::from("[production_nodes]\n");
    for (name, data) in &hosts {
        if name == "example_vps" {
            continue;
        }
        let host = data
            .get("ansible_host")
            .and_then(|v| v.as_str())
            .ok_or_else(|| Error::Other(format!("node {name} has no ansible_host")))?;
        let user = data
            .get("ansible_user")
            .and_then(|v| v.as_str())
            .ok_or_else(|| Error::Other(format!("node {name} has no ansible_user")))?;
        ini.push_str(&format!(
            "{name} ansible_host={host} ansible_user={user} ansible_ssh_private_key_file={}\n",
            fs::path_str(&managed_key)
        ));
    }
    stdfs::write(ini_path, ini)?;

    let mut command = Command::new("ansible-playbook");
    command
        .arg("-i")
        .arg(fs::path_str(ini_path))
        .arg(fs::path_str(&playbook));
    if let Some(node) = node {
        command.arg("--limit").arg(node);
    }
    if dry_run {
        command.arg("--check");
    }
    if !extra_vars.is_empty() {
        let rendered: Vec<String> = extra_vars
            .iter()
            .map(|(key, value)| format!("{key}={value}"))
            .collect();
        command.arg("--extra-vars").arg(rendered.join(" "));
    }
    command
        .current_dir(tools_root())
        .env("ANSIBLE_CONFIG", fs::path_str(&remote_root().join("ansible.cfg")));

    let outcome = command.status();
    let _ = stdfs::remove_file(ini_path);
    match outcome {
        Ok(status) => Ok(status.success()),
        Err(_) => Err(Error::Other(
            "[Errno 2] No such file or directory: 'ansible-playbook'".to_string(),
        )),
    }
}

/// Records a node in the project inventory.
fn add_to_inventory(name: &str, host: &str, dry_run: bool) -> Result<()> {
    add_to_inventory_at(&inventory_path(), name, host, dry_run)
}

/// Records a node in the given inventory, replacing any entry with the same
/// address.
pub fn add_to_inventory_at(path: &Path, name: &str, host: &str, dry_run: bool) -> Result<()> {
    let mut data = Json::Object(vec![(
        "production_nodes".to_string(),
        Json::Object(vec![("hosts".to_string(), Json::object())]),
    )]);
    if fs::exists(path) {
        if let Ok(text) = fs::read_text(path) {
            if let Ok(parsed) = crate::py::json::loads(&text) {
                data = parsed;
            }
        }
    }

    let hosts = data
        .get("production_nodes")
        .and_then(|n| n.get("hosts"))
        .and_then(|h| h.as_object())
        .cloned()
        .unwrap_or_default();
    let existing = hosts
        .iter()
        .find(|(_, entry)| entry.get("ansible_host").and_then(|v| v.as_str()) == Some(host))
        .map(|(n, _)| n.clone());

    if dry_run {
        println!("Node: {name} ({host})");
        return Ok(());
    }

    let Some(Json::Object(root)) = data_mut(&mut data, "production_nodes") else {
        return Err(Error::Other(
            "inventory has no production_nodes mapping".to_string(),
        ));
    };
    let Some((_, hosts_value)) = root.iter_mut().find(|(k, _)| k == "hosts") else {
        return Err(Error::Other("inventory has no hosts mapping".to_string()));
    };
    if hosts.iter().any(|(n, _)| n == "example_vps") {
        hosts_value.remove("example_vps");
    }
    if let Some(existing) = existing {
        if existing != name {
            hosts_value.remove(&existing);
        }
    }
    hosts_value.insert(
        name,
        Json::Object(vec![
            ("ansible_host".to_string(), Json::Str(host.to_string())),
            (
                "ansible_user".to_string(),
                Json::Str(DEVOPS_USER.to_string()),
            ),
        ]),
    );

    if let Some(parent) = path.parent() {
        stdfs::create_dir_all(parent)?;
    }
    stdfs::write(path, data.dumps_indent(4))?;
    println!("✅ Added {name} to inventory.");
    Ok(())
}

/// Mutable access to a key of a JSON object.
fn data_mut<'a>(value: &'a mut Json, key: &str) -> Option<&'a mut Json> {
    match value {
        Json::Object(items) => items.iter_mut().find(|(k, _)| k == key).map(|(_, v)| v),
        _ => None,
    }
}

/// Onboards a node: copies the key, provisions it and records it.
pub fn setup_node(connection: &str, name: Option<&str>, dry_run: bool) -> Result<()> {
    ensure_dirs()?;
    let key_path = generate_managed_key(&keys_dir())?;
    let public_key = PathBuf::from(format!("{}.pub", fs::path_str(&key_path)));
    let public_key = stdfs::canonicalize(&public_key).unwrap_or(public_key);

    let (initial_user, host) = match connection.split_once('@') {
        Some((user, host)) => (user.to_string(), host.to_string()),
        None => ("root".to_string(), connection.to_string()),
    };
    let name = name.unwrap_or(&host).to_string();

    println!("\n🔍 Auditing state for {host}...");
    if is_node_provisioned(&host) {
        println!("✨ Already provisioned.");
        return add_to_inventory(&name, &host, dry_run);
    }

    println!("\n--- Phase 1: Access ({host}) ---");
    if dry_run {
        println!("[DRY-RUN] Would run: ssh-copy-id {initial_user}@{host}");
    } else {
        let status = Command::new("ssh-copy-id")
            .args([
                "-o",
                "ConnectTimeout=10",
                &format!("{initial_user}@{host}"),
            ])
            .status();
        let ok = matches!(status, Ok(status) if status.success());
        if !ok {
            println!("❌ Failed key copy.");
            return Ok(());
        }
    }

    println!("\n--- Phase 2: Provisioning ---");
    let success = if dry_run {
        true
    } else {
        run_ansible(
            "setup_node.yml",
            None,
            &[
                ("devops_user", DEVOPS_USER.to_string()),
                ("pub_key_path", fs::path_str(&public_key)),
            ],
            dry_run,
        )?
    };
    if success {
        add_to_inventory(&name, &host, dry_run)?;
        println!("\n✨ Node {name} ready!");
    } else {
        println!("❌ Failed.");
    }
    Ok(())
}

/// Builds the command-line parser, shared with the help output.
fn build_parser() -> Parser {
    Parser::new("remote_manager.py")
        .description("UKSFTA Remote Manager")
        .subparsers("command")
        .subparser("setup", Some("Onboard VPS"), |p| {
            p.positional("host", Nargs::One, None)
                .positional("name", Nargs::Optional, None)
                .flag(&["--dry-run"], None)
        })
        .subparser("list", Some("List nodes"), |p| p)
        .subparser("test", Some("Test connectivity"), |p| p)
        .subparser("monitor", Some("Check health"), |p| p.option(&["--node"], None))
        .subparser("sync-secrets", Some("Sync keys"), |p| {
            p.option(&["--node"], None)
        })
        .subparser("fetch-artifacts", Some("Fetch builds"), |p| {
            p.option(&["--node"], None)
        })
        .subparser("provision", Some("Install stack"), |p| {
            p.option(&["--node"], None).flag(&["--dry-run"], None)
        })
        .subparser("backup", Some("Archive workspace"), |p| {
            p.positional("action", Nargs::One, None)
                .choices(&["setup", "create", "list"])
                .option(&["--node"], None)
                .option(&["--name"], Some("Archive name"))
        })
        .subparser("run", Some("Delegate command"), |p| {
            p.option(&["--node"], None)
                .flag(&["--no-sync"], None)
                .flag(&["--dry-run"], None)
                .positional("remote_args", Nargs::Remainder, None)
        })
}

/// `remote_manager.py`: manages the unit's distributed build nodes.
pub fn remote_manager(args: &[String]) -> Result<i32> {
    let parser = build_parser();
    let parsed = parser.parse(args)?;
    let command = parsed.str_or_empty("command");
    let node = parsed.str("node");
    let dry_run = parsed.flag("dry_run");
    let target = node.clone().unwrap_or_else(|| "all".to_string());
    let suffix = if dry_run { "[DRY-RUN]" } else { "" };

    match command.as_str() {
        "setup" => setup_node(
            &parsed.str_or_empty("host"),
            parsed.str("name").as_deref(),
            dry_run,
        )?,
        "list" => {
            let hosts = get_inventory();
            if hosts.is_empty() {
                println!("❌ No nodes found.");
                return Ok(0);
            }
            for (name, data) in &hosts {
                if name == "example_vps" {
                    continue;
                }
                let host = data
                    .get("ansible_host")
                    .and_then(|v| v.as_str())
                    .ok_or_else(|| Error::Other(format!("node {name} has no ansible_host")))?;
                let state = if is_node_provisioned(host) {
                    "OK"
                } else {
                    "OFFLINE"
                };
                println!(
                    "{} | {} | {state}",
                    text::ljust(name, 20),
                    text::ljust(host, 20)
                );
            }
        }
        "test" => {
            return Err(Error::Other(
                "name 'cmd_test' is not defined".to_string(),
            ))
        }
        "provision" => {
            println!("🚀 Provisioning stack on: {target} {suffix}");
            run_ansible("provision.yml", node.as_deref(), &[], dry_run)?;
        }
        "monitor" => {
            println!("📊 Monitoring nodes: {target} {suffix}");
            run_ansible("monitor.yml", node.as_deref(), &[], dry_run)?;
        }
        "sync-secrets" => {
            println!("🔐 Synchronizing secrets to: {target} {suffix}");
            run_ansible("sync_secrets.yml", node.as_deref(), &[], dry_run)?;
        }
        "fetch-artifacts" => {
            println!("📦 Fetching artifacts from: {target} {suffix}");
            run_ansible("fetch_artifacts.yml", node.as_deref(), &[], dry_run)?;
        }
        "backup" => cmd_backup(&parsed.str_or_empty("action"), node.as_deref(), parsed.str("name"))?,
        "run" => cmd_run(
            node.as_deref(),
            parsed.flag("no_sync"),
            dry_run,
            &parsed.list("remote_args"),
        )?,
        _ => print!("{}", parser.format_help()),
    }
    Ok(0)
}

/// Archives the remote workspace with Borg.
fn cmd_backup(action: &str, node: Option<&str>, name: Option<String>) -> Result<()> {
    let target = node.unwrap_or("all");
    match action {
        "setup" => {
            println!("📦 Initializing Borg Repository on: {target}");
            run_ansible(
                "backup_ops.yml",
                node,
                &[("operation", "setup".to_string())],
                false,
            )?;
        }
        "create" => {
            let archive = name.unwrap_or_else(|| {
                let seconds = std::time::SystemTime::now()
                    .duration_since(std::time::UNIX_EPOCH)
                    .map(|d| d.as_secs() as i64)
                    .unwrap_or(0);
                let (year, month, day, hour, minute, second) =
                    super::scanners::civil_from_unix(seconds);
                format!("workspace_{year:04}{month:02}{day:02}_{hour:02}{minute:02}{second:02}")
            });
            println!("📦 Creating Deduplicated Archive: {archive} on {target}");
            run_ansible(
                "backup_ops.yml",
                node,
                &[
                    ("operation", "create".to_string()),
                    ("archive_name", archive),
                ],
                false,
            )?;
        }
        _ => {
            println!("📂 Listing Archives on: {target}");
            run_ansible(
                "backup_ops.yml",
                node,
                &[("operation", "list".to_string())],
                false,
            )?;
        }
    }
    Ok(())
}

/// Delegates a workspace-manager command to a remote node.
fn cmd_run(
    node: Option<&str>,
    no_sync: bool,
    dry_run: bool,
    remote_args: &[String],
) -> Result<()> {
    let hosts = get_inventory();
    let mut target_name = node
        .filter(|name| hosts.iter().any(|(n, _)| n == name))
        .map(|n| n.to_string());
    if target_name.is_none() {
        target_name = hosts
            .iter()
            .find(|(_, data)| {
                data.get("ansible_host")
                    .and_then(|v| v.as_str())
                    .map(is_node_provisioned)
                    .unwrap_or(false)
            })
            .map(|(n, _)| n.clone());
    }
    let Some(target_name) = target_name else {
        println!("❌ No nodes found.");
        return Ok(());
    };

    let host = hosts
        .iter()
        .find(|(n, _)| *n == target_name)
        .and_then(|(_, data)| data.get("ansible_host"))
        .and_then(|v| v.as_str())
        .ok_or_else(|| Error::Other(format!("node {target_name} has no ansible_host")))?
        .to_string();
    let managed_key = stdfs::canonicalize(keys_dir().join(SSH_KEY_NAME))
        .unwrap_or_else(|_| keys_dir().join(SSH_KEY_NAME));
    let suffix = if dry_run { "[DRY-RUN]" } else { "" };

    if !no_sync {
        println!("🔄 Syncing workspace to {target_name} {suffix}...");
        let synced = run_ansible(
            "sync_workspace.yml",
            Some(&target_name),
            &[("local_root", format!("{}/", fs::path_str(&tools_root())))],
            dry_run,
        )?;
        if !synced && !dry_run {
            println!("❌ Sync failed.");
            return Ok(());
        }
    }

    let toolkit = remote_args.join(" ");
    println!("🖥️  Executing on {target_name}: {toolkit} {suffix}");
    let remote_command =
        format!("cd {REMOTE_WORKSPACE} && uksft-tools workspace_manager {toolkit}");
    if dry_run {
        println!(
            "[DRY-RUN] SSH: ssh -i {} {DEVOPS_USER}@{host} {remote_command}",
            fs::path_str(&managed_key)
        );
    } else {
        let _ = Command::new("ssh")
            .arg("-i")
            .arg(fs::path_str(&managed_key))
            .arg(format!("{DEVOPS_USER}@{host}"))
            .arg(&remote_command)
            .status();
    }
    Ok(())
}
