#!/bin/sh
set -eu

project_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
work_dir="$project_root/.codex-work/ffmpeg-build-arm64"
source_dir="$work_dir/ffmpeg-6.1.1"
lame_source_dir="$work_dir/lame-3.100"
lame_install_dir="$work_dir/lame-install"
ffmpeg_install_dir="$work_dir/ffmpeg-install"

ffmpeg_archive="$work_dir/ffmpeg-6.1.1.tar.xz"
lame_archive="$work_dir/lame-3.100.tar.gz"
mkdir -p "$work_dir"

fetch() {
	url=$1
	path=$2
	want_sha=$3
	if [ ! -f "$path" ]; then
		curl --fail --location --silent --show-error "$url" --output "$path"
	fi
	actual_sha=$(shasum -a 256 "$path" | awk '{print $1}')
	if [ "$actual_sha" != "$want_sha" ]; then
		echo "SHA-256 mismatch for $path: $actual_sha" >&2
		exit 1
	fi
}

fetch https://ffmpeg.org/releases/ffmpeg-6.1.1.tar.xz "$ffmpeg_archive" 8684f4b00f94b85461884c3719382f1261f0d9eb3d59640a1f4ac0873616f968
fetch https://downloads.sourceforge.net/project/lame/lame/3.100/lame-3.100.tar.gz "$lame_archive" ddfe36cab873794038ae2c1210557ad34857a4b6bdc515785d1da9e175b1da1e

mkdir -p "$source_dir" "$lame_source_dir" "$lame_install_dir" "$ffmpeg_install_dir"
tar -xJf "$ffmpeg_archive" -C "$source_dir" --strip-components=1
tar -xzf "$lame_archive" -C "$lame_source_dir" --strip-components=1

cd "$lame_source_dir"
./configure --prefix="$lame_install_dir" --disable-shared --enable-static --disable-frontend
make -j"$(sysctl -n hw.ncpu)"
make install

cat > "$work_dir/libmp3lame.pc" <<EOF
prefix=$lame_install_dir
exec_prefix=\${prefix}
libdir=\${prefix}/lib
includedir=\${prefix}/include

Name: libmp3lame
Description: LAME MP3 encoder
Version: 3.100
Libs: -L\${libdir} -lmp3lame
Libs.private: -lm
Cflags: -I\${includedir}
EOF

cd "$source_dir"
PKG_CONFIG_PATH="$work_dir" ./configure \
	--prefix="$ffmpeg_install_dir" \
	--arch=arm64 \
	--cc=clang \
	--extra-cflags="-I$lame_install_dir/include" \
	--extra-ldflags="-L$lame_install_dir/lib" \
	--disable-shared \
	--enable-static \
	--disable-autodetect \
	--disable-ffplay \
	--disable-doc \
	--disable-debug \
	--disable-network \
	--enable-gpl \
	--enable-libmp3lame \
	--enable-ffmpeg \
	--enable-ffprobe \
	--enable-demuxers \
	--enable-muxers \
	--enable-parsers \
	--enable-bsfs \
	--enable-decoders \
	--enable-encoders \
	--enable-protocol=file,pipe
make -j"$(sysctl -n hw.ncpu)"
make install

cp "$ffmpeg_install_dir/bin/ffmpeg" "$project_root/resources/darwin-arm64/ffmpeg"
cp "$ffmpeg_install_dir/bin/ffprobe" "$project_root/resources/darwin-arm64/ffprobe"
chmod 755 "$project_root/resources/darwin-arm64/ffmpeg" "$project_root/resources/darwin-arm64/ffprobe"
shasum -a 256 "$project_root/resources/darwin-arm64/ffmpeg" "$project_root/resources/darwin-arm64/ffprobe"
