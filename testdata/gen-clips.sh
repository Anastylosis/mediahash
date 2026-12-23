#!/bin/bash
# Makes the clips for TestParityWithStash in the folder given: every container,
# pixel format and shape that has made a difference, a few seconds each.
set -e
mkdir -p "$1" && cd "$1"
F="ffmpeg -v error -y"
S="testsrc2=duration=10:size=320x240:rate=25"
$F -f lavfi -i "$S" -pix_fmt yuv420p -c:v libx264 -g 50 normal.mp4 &
$F -f lavfi -i "$S" -pix_fmt yuv420p -c:v libx264 -g 50 normal.mkv &
$F -f lavfi -i "testsrc2=duration=0.04:size=320x240:rate=25" -pix_fmt yuv420p -c:v libx264 oneframe.mp4 &
$F -f lavfi -i "testsrc2=duration=0.4:size=320x240:rate=25" -pix_fmt yuv420p -c:v libx264 short04.mp4 &
$F -f lavfi -i "testsrc2=duration=2:size=320x240:rate=25" -f lavfi -i "sine=duration=8" -pix_fmt yuv420p -c:v libx264 -c:a aac longaudio.mp4 &
$F -f lavfi -i "testsrc2=duration=2:size=320x240:rate=25" -f lavfi -i "sine=duration=8" -pix_fmt yuv420p -c:v libx264 -c:a aac longaudio.mkv &
$F -f lavfi -i "$S,format=yuva420p,geq=lum='lum(X,Y)':cb='cb(X,Y)':cr='cr(X,Y)':a='255*X/W'" -c:v libvpx-vp9 -pix_fmt yuva420p -b:v 300k -t 4 alpha_vp9.webm &
$F -f lavfi -i "$S,format=rgba,geq=r='r(X,Y)':g='g(X,Y)':b='b(X,Y)':a='255*X/W'" -c:v png -t 2 alpha_png.mov &
$F -f lavfi -i "$S,format=rgba,geq=r='r(X,Y)':g='g(X,Y)':b='b(X,Y)':a='255*X/W'" -c:v qtrle -t 2 alpha_qtrle.mov &
$F -f lavfi -i "$S" -t 3 -vf "fps=10,scale=160:-1" anim.gif &
wait
$F -f lavfi -i "$S" -pix_fmt gray -c:v ffv1 -t 3 gray_ffv1.mkv &
$F -f lavfi -i "$S" -pix_fmt gray10le -c:v ffv1 -t 3 gray10_ffv1.mkv &
$F -f lavfi -i "$S" -pix_fmt yuv420p10le -c:v libx264 -t 5 yuv10.mp4 &
$F -f lavfi -i "$S" -pix_fmt rgb565le -c:v rawvideo -t 2 rgb565.nut &
$F -f lavfi -i "$S" -pix_fmt rgb555le -c:v rawvideo -t 2 rgb555.avi &
$F -f lavfi -i "$S" -pix_fmt monob -c:v rawvideo -t 2 monob.nut &
$F -f lavfi -i "$S" -pix_fmt pal8 -c:v rawvideo -t 2 pal8.nut &
$F -f lavfi -i "$S" -pix_fmt yuv444p12le -c:v libx265 -x265-params log-level=error -t 3 yuv444p12.mkv &
$F -f lavfi -i "$S" -pix_fmt yuv420p -c:v libx264 -metadata:s:v rotate=90 -t 5 rot_tmp.mp4 &
wait
$F -display_rotation 90 -i rot_tmp.mp4 -c copy rot90.mp4; rm -f rot_tmp.mp4
$F -f lavfi -i "testsrc2=duration=5:size=161x91:rate=25" -pix_fmt yuv444p -c:v libx264 odd161x91.mkv &
$F -f lavfi -i "testsrc2=duration=5:size=90x1600:rate=25" -pix_fmt yuv420p -c:v libx264 tall.mp4 &
$F -f lavfi -i "testsrc2=duration=5:size=1920x32:rate=25" -pix_fmt yuv420p -c:v libx264 wide.mp4 &
$F -f lavfi -i "testsrc2=duration=5:size=16x16:rate=25" -pix_fmt yuv420p -c:v libx264 tiny.mp4 &
$F -f lavfi -i "testsrc2=duration=5:size=320x240:rate=25" -pix_fmt yuv420p -c:v libx264 -bsf:v h264_mp4toannexb -f mpegts a43.ts &
$F -f lavfi -i "testsrc2=duration=5:size=320x180:rate=25" -pix_fmt yuv420p -c:v libx264 -bsf:v h264_mp4toannexb -f mpegts a169.ts &
$F -f lavfi -i "testsrc2=duration=5:size=320x400:rate=25" -pix_fmt yuv420p -c:v libx264 -bsf:v h264_mp4toannexb -f mpegts a45.ts &
$F -f lavfi -i "$S" -pix_fmt yuv420p -c:v libx264 -f h264 raw.h264 &
$F -f lavfi -i "$S" -pix_fmt yuv420p -c:v libx264 -f matroska - > nodur_pipe.mkv &
$F -f lavfi -i "$S" -pix_fmt yuv420p -c:v libx264 -output_ts_offset 3600 -f mpegts tsoffset.ts &
$F -f lavfi -i "$S" -pix_fmt yuv420p -c:v wmv2 normal.wmv &
$F -f lavfi -i "$S" -pix_fmt yuv420p -c:v flv normal.flv &
$F -f lavfi -i "$S" -pix_fmt yuv420p -c:v mpeg4 normal.avi &
$F -f lavfi -i "$S" -frames:v 1 still.png &
# Two fields to a frame, frames of uneven length, HDR, and files with a second video:
# another film or the cover.
$F -f lavfi -i "$S" -vf "tinterlace=interleave_top,setfield=tff" -c:v mpeg2video -flags +ildct+ilme -b:v 2M interlaced.mpg &
$F -f lavfi -i "$S" -vf "tinterlace=interleave_top,setfield=tff" -c:v mpeg2video -b:v 2M -f vob dvd.vob &
$F -f lavfi -i "$S" -vf "select='not(mod(n,3))+lt(n,60)'" -fps_mode vfr -pix_fmt yuv420p -c:v libx264 vfr.mkv &
$F -f lavfi -i "$S" -pix_fmt yuv420p10le -c:v libx265 -x265-params log-level=error:hdr10=1 -color_primaries bt2020 -color_trc smpte2084 -colorspace bt2020nc hdr.mkv &
$F -f lavfi -i "$S" -c:v rv20 -b:v 800k real.rm &
$F -f lavfi -i "$S" -f lavfi -i "mandelbrot=size=640x480:rate=25" -t 10 -map 0:v -map 1:v -pix_fmt yuv420p -c:v libx264 twovideos.mkv &
$F -f lavfi -i "$S" -f lavfi -i "smptebars=size=600x600" -map 0:v -map 1:v -c:v:0 libx264 -pix_fmt:v:0 yuv420p -c:v:1 mjpeg -pix_fmt:v:1 yuvj420p -frames:v:1 1 -disposition:v:1 attached_pic cover.mp4 &
wait
# Over an hour, few frames and far between the key frames.
$F -f lavfi -i "testsrc2=duration=4500:size=160x120:rate=2" -pix_fmt yuv420p -c:v libx264 -preset ultrafast -g 400 long.mkv &
wait
cat a43.ts a169.ts > aspect_43_then_169.ts
cat a169.ts a43.ts > aspect_169_then_43.ts
cat a43.ts a45.ts a169.ts > aspect_3way.ts
head -c $(( $(wc -c < normal.mp4) / 2 )) normal.mp4 > truncated.mp4
head -c $(( $(wc -c < normal.mkv) / 2 )) normal.mkv > truncated.mkv
$F -f lavfi -i "$S" -pix_fmt yuv420p -c:v libx264 -movflags frag_keyframe+empty_moov -f mp4 frag.mp4
head -c $(( $(wc -c < frag.mp4) * 6 / 10 )) frag.mp4 > frag_truncated.mp4
cp normal.mp4 "./-dash.mp4"; cp normal.mp4 "co:lon.mp4"; cp normal.mp4 "spa ce üñí 'q'.mp4"; cp normal.mp4 "pct%03d.mp4"
$F -f lavfi -i "testsrc2=duration=20:size=320x240:rate=25" -pix_fmt yuv420p -c:v libx264 -g 25 -f mpegts real_g25.ts
$F -f lavfi -i "testsrc2=duration=20:size=320x240:rate=25" -f lavfi -i "sine=duration=20" -pix_fmt yuv420p -c:v libx264 -g 250 -c:a aac -f mpegts real_g250_audio.ts

# Images. avif goes through ffmpeg, the rest does not. No webp: Stash itself reads
# it in Go, phasher through ffmpeg.
P="testsrc2=duration=1:size=640x480:rate=1"
$F -f lavfi -i "$P" -frames:v 1 -q:v 3 photo.jpg
$F -f lavfi -i "$P" -frames:v 1 -vf "format=yuvj444p" -q:v 2 photo444.jpg
$F -f lavfi -i "$P,format=gray" -frames:v 1 gray.jpg
$F -f lavfi -i "$P" -frames:v 1 picture.bmp
$F -f lavfi -i "$P,format=rgba,geq=r='r(X,Y)':g='g(X,Y)':b='b(X,Y)':a='255*X/W'" -frames:v 1 alpha.png
$F -f lavfi -i "$P,format=rgb48" -frames:v 1 deep.png
if ffmpeg -v error -encoders | grep -q libaom-av1; then
	$F -f lavfi -i "$P" -frames:v 1 -c:v libaom-av1 -cpu-used 8 -still-picture 1 modern.avif
fi

# A failed job in the background goes unnoticed above.
[ "$(ls | wc -l)" -ge 60 ] || { echo "some clips could not be made" >&2; exit 1; }
