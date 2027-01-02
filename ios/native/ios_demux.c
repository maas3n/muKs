#include "ios_demux.h"

#include <libavcodec/avcodec.h>
#include <libavcodec/bsf.h>
#include <libavformat/avformat.h>
#include <libavutil/avutil.h>
#include <stdio.h>
#include <string.h>

static void set_err(char *err, size_t err_len, int code, const char *what) {
    char detail[256];
    if (!err || err_len == 0) return;
    av_strerror(code, detail, sizeof(detail));
    snprintf(err, err_len, "%s: %s", what, detail);
}

static int is_media(enum AVMediaType kind) {
    return kind == AVMEDIA_TYPE_VIDEO || kind == AVMEDIA_TYPE_AUDIO || kind == AVMEDIA_TYPE_SUBTITLE;
}

static int kind_code(enum AVMediaType kind) {
    if (kind == AVMEDIA_TYPE_VIDEO) return 1;
    if (kind == AVMEDIA_TYPE_AUDIO) return 2;
    if (kind == AVMEDIA_TYPE_SUBTITLE) return 3;
    return 0;
}

static const char *demux_mux(enum AVCodecID codec, const char **extension, const char **filter) {
    *filter = NULL;
    switch (codec) {
    case AV_CODEC_ID_H264: *extension = "h264"; *filter = "h264_mp4toannexb"; return "h264";
    case AV_CODEC_ID_HEVC: *extension = "h265"; *filter = "hevc_mp4toannexb"; return "hevc";
    case AV_CODEC_ID_MPEG2VIDEO: *extension = "mpeg2"; return "mpeg2video";
    case AV_CODEC_ID_MPEG1VIDEO: *extension = "mpeg1"; return "mpeg1video";
    case AV_CODEC_ID_MPEG4: *extension = "m4v"; return "m4v";
    case AV_CODEC_ID_AC3: *extension = "ac3"; return "ac3";
    case AV_CODEC_ID_EAC3: *extension = "eac3"; return "eac3";
    case AV_CODEC_ID_DTS: *extension = "dts"; return "dts";
    case AV_CODEC_ID_AAC: *extension = "aac"; return "adts";
    case AV_CODEC_ID_MP2: *extension = "mp2"; return "mp2";
    case AV_CODEC_ID_MP3: *extension = "mp3"; return "mp3";
    case AV_CODEC_ID_FLAC: *extension = "flac"; return "flac";
    case AV_CODEC_ID_TRUEHD: *extension = "thd"; return "truehd";
    case AV_CODEC_ID_SUBRIP: *extension = "srt"; return "srt";
    case AV_CODEC_ID_ASS: *extension = "ass"; return "ass";
    case AV_CODEC_ID_SSA: *extension = "ssa"; return "ass";
    case AV_CODEC_ID_HDMV_PGS_SUBTITLE: *extension = "sup"; return "sup";
    case AV_CODEC_ID_DVD_SUBTITLE: *extension = "sub"; return "vob";
    case AV_CODEC_ID_PCM_S16LE:
    case AV_CODEC_ID_PCM_S24LE:
    case AV_CODEC_ID_PCM_S32LE: *extension = "wav"; return "wav";
    default: return NULL;
    }
}

static void write_log(const char *path, const char *text) {
    FILE *file = fopen(path, "wb");
    if (!file) return;
    fputs(text ? text : "ffmpeg produced no log.\n", file);
    if (!text || text[strlen(text) - 1] != '\n') fputc('\n', file);
    fclose(file);
}

static void chapter_clock(FILE *file, int64_t ms) {
    fprintf(file, "%02lld:%02lld:%02lld.%03lld",
        (long long)(ms / 3600000), (long long)(ms / 60000 % 60),
        (long long)(ms / 1000 % 60), (long long)(ms % 1000));
}

static int write_chapters_txt(AVFormatContext *input, const char *directory) {
    char filename[1024];
    if (!input || !input->nb_chapters) return 0;
    snprintf(filename, sizeof(filename), "%s/Chapters.txt", directory);
    FILE *file = fopen(filename, "wb");
    if (!file) return AVERROR(EIO);
    for (unsigned i = 0; i < input->nb_chapters; ++i) {
        AVChapter *ch = input->chapters[i];
        AVDictionaryEntry *label = av_dict_get(ch->metadata, "title", NULL, 0);
        int64_t ms = av_rescale_q(ch->start, ch->time_base, (AVRational){1, 1000});
        fprintf(file, "CHAPTER%02u=", i + 1);
        chapter_clock(file, ms);
        fprintf(file, "\nCHAPTER%02uNAME=", i + 1);
        if (label) {
            for (const char *p = label->value; *p; ++p) fputc(*p == '\r' || *p == '\n' ? ' ' : *p, file);
        } else {
            fprintf(file, "Chapter %u", i + 1);
        }
        fputc('\n', file);
    }
    int bad = ferror(file);
    if (fclose(file) || bad) return AVERROR(EIO);
    return 0;
}

static int copy_chapters(AVFormatContext *input, AVFormatContext *output) {
    if (!input->nb_chapters) return 0;
    output->chapters = av_calloc(input->nb_chapters, sizeof(*output->chapters));
    if (!output->chapters) return AVERROR(ENOMEM);
    for (unsigned i = 0; i < input->nb_chapters; ++i) {
        AVChapter *src = input->chapters[i];
        AVChapter *dst = av_mallocz(sizeof(*dst));
        if (!dst) return AVERROR(ENOMEM);
        dst->id = src->id;
        dst->time_base = src->time_base;
        dst->start = src->start;
        dst->end = src->end;
        av_dict_copy(&dst->metadata, src->metadata, 0);
        output->chapters[i] = dst;
        output->nb_chapters = i + 1;
    }
    return 0;
}

static int wanted(const int *indexes, int count, int index) {
    if (count <= 0) return 1;
    for (int i = 0; i < count; ++i) if (indexes[i] == index) return 1;
    return 0;
}

int ios_probe(const char *path, IosStream *streams, int capacity, int *chapter_count, long long *duration_ms, char *err, size_t err_len) {
    AVFormatContext *input = NULL;
    int ret = avformat_open_input(&input, path, NULL, NULL);
    if (ret < 0) { set_err(err, err_len, ret, "open"); return ret; }
    ret = avformat_find_stream_info(input, NULL);
    if (ret < 0) { set_err(err, err_len, ret, "probe"); avformat_close_input(&input); return ret; }
    int found = 0;
    for (unsigned i = 0; i < input->nb_streams; ++i) {
        AVStream *stream = input->streams[i];
        if (!is_media(stream->codecpar->codec_type)) continue;
        if (found < capacity && streams) {
            const AVCodecDescriptor *desc = avcodec_descriptor_get(stream->codecpar->codec_id);
            streams[found].index = (int)i;
            streams[found].kind = kind_code(stream->codecpar->codec_type);
            snprintf(streams[found].codec, sizeof(streams[found].codec), "%s", desc ? desc->name : "unknown");
        }
        ++found;
    }
    if (chapter_count) *chapter_count = (int)input->nb_chapters;
    if (duration_ms) {
        *duration_ms = input->duration > 0 ? input->duration / (AV_TIME_BASE / 1000) : 0;
    }
    avformat_close_input(&input);
    if (found == 0) { snprintf(err, err_len, "no audio, video, or subtitle streams"); return -1; }
    return found;
}

int ios_demux(const char *path, const char *directory, const int *indexes, int count, int chapters, char *err, size_t err_len) {
    AVFormatContext *input = NULL;
    AVPacket *packet = av_packet_alloc();
    char log_path[1024];
    char log_text[2048];
    int ret = avformat_open_input(&input, path, NULL, NULL);
    snprintf(log_path, sizeof(log_path), "%s/ffmpeg.log.txt", directory);
    snprintf(log_text, sizeof(log_text), "ffmpeg demux (in-process, no eac3to)\nsource: %s\n", path ? path : "");
    if (ret < 0 || !packet) { set_err(err, err_len, ret < 0 ? ret : AVERROR(ENOMEM), "open"); write_log(log_path, log_text); av_packet_free(&packet); return ret < 0 ? ret : AVERROR(ENOMEM); }
    ret = avformat_find_stream_info(input, NULL);
    if (ret < 0) { set_err(err, err_len, ret, "probe"); goto done; }
    int wrote = 0;
    for (unsigned i = 0; i < input->nb_streams; ++i) {
        AVStream *src = input->streams[i];
        const char *extension = NULL, *filter = NULL, *muxer = NULL;
        AVFormatContext *out = NULL;
        AVBSFContext *bsf = NULL;
        char dest[1024];
        if (!is_media(src->codecpar->codec_type) || !wanted(indexes, count, (int)i)) continue;
        muxer = demux_mux(src->codecpar->codec_id, &extension, &filter);
        if (!muxer) { snprintf(err, err_len, "unsupported codec on stream %u", i); ret = AVERROR(ENOSYS); goto done; }
        snprintf(dest, sizeof(dest), "%s/track-%02u.%s", directory, i, extension);
        ret = avformat_alloc_output_context2(&out, NULL, muxer, dest);
        if (ret < 0 || !out) { set_err(err, err_len, ret, "output"); avformat_free_context(out); goto done; }
        AVStream *dst = avformat_new_stream(out, NULL);
        if (!dst) { ret = AVERROR(ENOMEM); avformat_free_context(out); goto done; }
        if (filter) {
            const AVBitStreamFilter *desc = av_bsf_get_by_name(filter);
            if (!desc || av_bsf_alloc(desc, &bsf) < 0) { ret = AVERROR(ENOSYS); avformat_free_context(out); goto done; }
            avcodec_parameters_copy(bsf->par_in, src->codecpar);
            bsf->time_base_in = src->time_base;
            if ((ret = av_bsf_init(bsf)) < 0) { av_bsf_free(&bsf); avformat_free_context(out); set_err(err, err_len, ret, "bitstream filter"); goto done; }
        }
        avcodec_parameters_copy(dst->codecpar, bsf ? bsf->par_out : src->codecpar);
        dst->codecpar->codec_tag = 0;
        dst->time_base = src->time_base;
        ret = avio_open(&out->pb, dest, AVIO_FLAG_WRITE);
        if (ret >= 0) ret = avformat_write_header(out, NULL);
        if (ret < 0) { set_err(err, err_len, ret, "write header"); av_bsf_free(&bsf); avio_closep(&out->pb); avformat_free_context(out); goto done; }
        /* One pass per selected stream keeps the phone implementation small. */
        av_seek_frame(input, -1, 0, AVSEEK_FLAG_BACKWARD);
        while ((ret = av_read_frame(input, packet)) >= 0) {
            if (packet->stream_index != (int)i) { av_packet_unref(packet); continue; }
            if (bsf) {
                if ((ret = av_bsf_send_packet(bsf, packet)) < 0) break;
                while ((ret = av_bsf_receive_packet(bsf, packet)) >= 0) {
                    av_packet_rescale_ts(packet, bsf->time_base_out, dst->time_base);
                    packet->stream_index = 0;
                    ret = av_interleaved_write_frame(out, packet);
                    av_packet_unref(packet);
                    if (ret < 0) break;
                }
                if (ret == AVERROR(EAGAIN) || ret == AVERROR_EOF) ret = 0;
            } else {
                av_packet_rescale_ts(packet, src->time_base, dst->time_base);
                packet->stream_index = 0;
                ret = av_interleaved_write_frame(out, packet);
                av_packet_unref(packet);
            }
            if (ret < 0) break;
        }
        if (ret == AVERROR_EOF) ret = 0;
        if (ret == 0 && bsf) {
            av_bsf_send_packet(bsf, NULL);
            while ((ret = av_bsf_receive_packet(bsf, packet)) >= 0) {
                packet->stream_index = 0;
                ret = av_interleaved_write_frame(out, packet);
                av_packet_unref(packet);
                if (ret < 0) break;
            }
            if (ret == AVERROR_EOF) ret = 0;
        }
        if (ret == 0) ret = av_write_trailer(out);
        av_bsf_free(&bsf);
        avio_closep(&out->pb);
        avformat_free_context(out);
        if (ret < 0) { set_err(err, err_len, ret, "demux"); goto done; }
        strncat(log_text, dest, sizeof(log_text) - strlen(log_text) - 1);
        strncat(log_text, "\n", sizeof(log_text) - strlen(log_text) - 1);
        ++wrote;
    }
    if (wrote == 0) { snprintf(err, err_len, "no supported streams selected"); ret = AVERROR(EINVAL); goto done; }
    if (chapters && (ret = write_chapters_txt(input, directory)) < 0) { set_err(err, err_len, ret, "chapters"); goto done; }
    ret = 0;
done:
    write_log(log_path, log_text);
    av_packet_free(&packet);
    avformat_close_input(&input);
    return ret;
}

int ios_remux(const char *path, const char *output_mkv, const int *indexes, int count, int chapters, char *err, size_t err_len) {
    AVFormatContext *input = NULL, *output = NULL;
    AVPacket *packet = av_packet_alloc();
    int *map = NULL;
    char log_path[1024];
    char log_text[1024];
    int ret = avformat_open_input(&input, path, NULL, NULL);
    snprintf(log_path, sizeof(log_path), "%s", output_mkv ? output_mkv : "ffmpeg.log.txt");
    {
        size_t n = strlen(log_path);
        const char *slash = strrchr(log_path, '/');
        if (slash) snprintf(log_path + (slash - log_path) + 1, sizeof(log_path) - (size_t)(slash - log_path) - 1, "ffmpeg.log.txt");
        else snprintf(log_path, sizeof(log_path), "ffmpeg.log.txt");
        (void)n;
    }
    snprintf(log_text, sizeof(log_text), "ffmpeg remux (in-process, no eac3to)\nsource: %s\noutput: %s\n", path ? path : "", output_mkv ? output_mkv : "");
    if (ret < 0 || !packet) { set_err(err, err_len, ret < 0 ? ret : AVERROR(ENOMEM), "open"); write_log(log_path, log_text); av_packet_free(&packet); return ret < 0 ? ret : AVERROR(ENOMEM); }
    ret = avformat_find_stream_info(input, NULL);
    if (ret < 0) { set_err(err, err_len, ret, "probe"); goto done; }
    map = av_calloc(input->nb_streams, sizeof(*map));
    if (!map) { ret = AVERROR(ENOMEM); goto done; }
    for (unsigned i = 0; i < input->nb_streams; ++i) map[i] = -1;
    ret = avformat_alloc_output_context2(&output, NULL, "matroska", output_mkv);
    if (ret < 0 || !output) { set_err(err, err_len, ret, "mkv"); goto done; }
    for (unsigned i = 0; i < input->nb_streams; ++i) {
        AVStream *src = input->streams[i];
        AVStream *dst;
        if (!is_media(src->codecpar->codec_type) || !wanted(indexes, count, (int)i)) continue;
        dst = avformat_new_stream(output, NULL);
        if (!dst) { ret = AVERROR(ENOMEM); goto done; }
        avcodec_parameters_copy(dst->codecpar, src->codecpar);
        dst->codecpar->codec_tag = 0;
        dst->time_base = src->time_base;
        map[i] = dst->index;
    }
    if (output->nb_streams == 0) { snprintf(err, err_len, "no streams selected"); ret = AVERROR(EINVAL); goto done; }
    if (chapters) {
        av_dict_copy(&output->metadata, input->metadata, 0);
        if ((ret = copy_chapters(input, output)) < 0) { set_err(err, err_len, ret, "chapters"); goto done; }
    }
    ret = avio_open(&output->pb, output_mkv, AVIO_FLAG_WRITE);
    if (ret >= 0) ret = avformat_write_header(output, NULL);
    if (ret < 0) { set_err(err, err_len, ret, "write header"); goto done; }
    while ((ret = av_read_frame(input, packet)) >= 0) {
        AVStream *src, *dst;
        int out_index;
        if (packet->stream_index < 0 || (unsigned)packet->stream_index >= input->nb_streams) { av_packet_unref(packet); continue; }
        out_index = map[packet->stream_index];
        if (out_index < 0) { av_packet_unref(packet); continue; }
        src = input->streams[packet->stream_index];
        dst = output->streams[out_index];
        av_packet_rescale_ts(packet, src->time_base, dst->time_base);
        packet->stream_index = out_index;
        ret = av_interleaved_write_frame(output, packet);
        av_packet_unref(packet);
        if (ret < 0) break;
    }
    if (ret == AVERROR_EOF) ret = 0;
    if (ret == 0) ret = av_write_trailer(output);
    if (ret == 0 && chapters && output_mkv) {
        char dir[1024];
        char *slash;
        snprintf(dir, sizeof(dir), "%s", output_mkv);
        slash = strrchr(dir, '/');
        if (slash) {
            *slash = 0;
            if ((ret = write_chapters_txt(input, dir)) < 0) set_err(err, err_len, ret, "chapters");
        }
    }
    if (ret < 0 && err && err[0] == 0) set_err(err, err_len, ret, "remux");
done:
    write_log(log_path, log_text);
    if (output) { avio_closep(&output->pb); avformat_free_context(output); }
    av_free(map);
    av_packet_free(&packet);
    avformat_close_input(&input);
    return ret;
}
