#ifndef MUKS_IOS_DEMUX_H
#define MUKS_IOS_DEMUX_H

#include <stddef.h>

typedef struct {
    int index;
    int kind; /* 1 video, 2 audio, 3 subtitle */
    char codec[64];
} IosStream;

/* Returns the number of media streams, or a negative AVERROR.
 * chapter_count and duration_ms may be NULL. */
int ios_probe(const char *path, IosStream *streams, int capacity, int *chapter_count, long long *duration_ms, char *err, size_t err_len);

/* Stream-copies the selected indexes into directory as track-NN.ext.
 * A count of 0 copies every supported media stream.
 * chapters writes Chapters.txt in that directory when the file has chapters.
 * Writes ffmpeg.log.txt. */
int ios_demux(const char *path, const char *directory, const int *indexes, int count, int chapters, char *err, size_t err_len);

/* Stream-copies the selected indexes into one Matroska file.
 * chapters copies the source chapters into that MKV. Writes ffmpeg.log.txt beside it. */
int ios_remux(const char *path, const char *output_mkv, const int *indexes, int count, int chapters, char *err, size_t err_len);

#endif
