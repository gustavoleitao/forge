#!/usr/bin/env bash
# Instala o binário mais recente do forge a partir dos releases do GitHub.
# Uso: curl -fsSL https://raw.githubusercontent.com/gustavoleitao/forge/main/install.sh | sh
set -euo pipefail

REPO="gustavoleitao/forge"
INSTALL_DIR="${FORGE_INSTALL_DIR:-/usr/local/bin}"

os="$(uname -s | tr '[:upper:]' '[:lower:]')"
arch="$(uname -m)"
case "$arch" in
  x86_64) arch="amd64" ;;
  aarch64|arm64) arch="arm64" ;;
  *) echo "Arquitetura não suportada: $arch" >&2; exit 1 ;;
esac

case "$os" in
  darwin|linux) ;;
  *) echo "Sistema operacional não suportado: $os" >&2; exit 1 ;;
esac

version="$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" | grep '"tag_name"' | sed -E 's/.*"([^"]+)".*/\1/')"
if [ -z "$version" ]; then
  echo "Não foi possível determinar a última versão de ${REPO}" >&2
  exit 1
fi

archive="forge_${os}_${arch}.tar.gz"
url="https://github.com/${REPO}/releases/download/${version}/${archive}"

tmpdir="$(mktemp -d)"
trap 'rm -rf "$tmpdir"' EXIT

echo "Baixando ${url}..."
curl -fsSL "$url" -o "${tmpdir}/${archive}"
tar -xzf "${tmpdir}/${archive}" -C "$tmpdir" forge

install -m 0755 "${tmpdir}/forge" "${INSTALL_DIR}/forge"
echo "forge instalado em ${INSTALL_DIR}/forge"
