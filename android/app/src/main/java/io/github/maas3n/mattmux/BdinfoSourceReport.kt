package io.github.maas3n.mattmux

import java.io.File

/**
 * BDInfo report of a Blu-ray source. The file is written beside the source,
 * never beside the remux or demux output. eac3to is not used on Android;
 * this only runs the bundled bdinfo-rs binary.
 */
internal object BdinfoSourceReport {
    fun assetPath(abi: String): String? = when {
        abi.startsWith("arm64") -> "bdinfo/arm64-v8a/bdinfo-rs"
        abi.startsWith("x86_64") -> "bdinfo/x86_64/bdinfo-rs"
        else -> null
    }

    /** Copies the ABI's packaged bdinfo-rs into app storage and marks it executable. */
    fun installedBinary(packaged: File, filesDir: File): File {
        val dest = File(filesDir, "bdinfo-rs")
        if (packaged.isFile && (!dest.isFile || dest.length() != packaged.length())) {
            packaged.copyTo(dest, overwrite = true)
            dest.setExecutable(true)
        }
        return dest
    }

    fun reportDirectory(source: File): File {
        return if (source.isDirectory) source else source.parentFile ?: source
    }

    fun command(binary: File, source: File): List<String> {
        val dir = reportDirectory(source)
        return listOf(binary.absolutePath, "--whole", "--no-banner", source.absolutePath, dir.absolutePath)
    }

    /**
     * Runs bdinfo-rs against the source. A successful scan leaves
     * `BDINFO.<label>.txt` in the source folder or beside the ISO.
     * Failure still leaves `BDINFO.txt` there when the folder is writable.
     */
    fun write(binary: File, source: File): File {
        val dir = reportDirectory(source)
        require(dir.isDirectory) { "BDInfo report folder is not writable: $dir" }
        if (!binary.isFile || !binary.canExecute()) {
            return writeFallback(dir, "bdinfo-rs was not found in the muKsMaTT Android package.")
        }
        val started = System.currentTimeMillis() - 1000
        val process = ProcessBuilder(command(binary, source))
            .redirectErrorStream(true)
            .start()
        val output = process.inputStream.bufferedReader().use { it.readText() }
        val code = process.waitFor()
        val fresh = dir.listFiles().orEmpty().any { file ->
            file.isFile &&
                file.name.startsWith("BDINFO") &&
                file.name.endsWith(".txt", ignoreCase = true) &&
                file.length() > 0 &&
                file.lastModified() >= started
        }
        if (fresh) {
            return dir
        }
        var text = output.trim()
        if (code != 0) {
            if (text.isNotEmpty()) text += "\n"
            text += "bdinfo-rs exit $code"
        }
        if (text.isEmpty()) text = "bdinfo-rs produced no report."
        val lower = text.lowercase()
        if ("aacs" in lower || code == 4) {
            text += "\nbdinfo-rs does not measure an AACS-encrypted disc. Use a decrypted BDMV folder or a decrypted ISO."
        }
        return writeFallback(dir, text)
    }

    private fun writeFallback(dir: File, text: String): File {
        val file = File(dir, "BDINFO.txt")
        val body = if (text.endsWith("\n")) text else text + "\n"
        file.writeText(body)
        return file
    }
}
