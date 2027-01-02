package io.github.maas3n.mattmux

import java.io.File
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class BdinfoSourceReportTest {
    @Test
    fun reportStaysWithTheSourceDiscOrIso() {
        val root = File("/movies")
        val disc = File(root, "MOVIE")
        assertEquals(disc, BdinfoSourceReport.reportDirectory(disc))
        val iso = File(root, "movie.iso")
        assertEquals(root, BdinfoSourceReport.reportDirectory(iso))
    }

    @Test
    fun assetPathsMatchThePackagedAbis() {
        assertEquals("bdinfo/arm64-v8a/bdinfo-rs", BdinfoSourceReport.assetPath("arm64-v8a"))
        assertEquals("bdinfo/x86_64/bdinfo-rs", BdinfoSourceReport.assetPath("x86_64"))
        assertEquals(null, BdinfoSourceReport.assetPath("armeabi-v7a"))
    }

    @Test
    fun commandScansTheWholeSource() {
        val binary = File("/tools/bdinfo-rs")
        val disc = File("/movies/MOVIE")
        assertEquals(
            listOf(binary.absolutePath, "--whole", "--no-banner", disc.absolutePath, disc.absolutePath),
            BdinfoSourceReport.command(binary, disc),
        )
    }

    @Test
    fun missingBinaryWritesFallbackBesideTheIso() {
        val root = createTempDir(prefix = "bdinfo-src")
        try {
            val iso = File(root, "movie.iso").apply { writeText("iso") }
            val binary = File(root, "missing-bdinfo-rs")
            val written = BdinfoSourceReport.write(binary, iso)
            assertEquals(File(root, "BDINFO.txt"), written)
            assertTrue(written.readText().contains("not found"))
        } finally {
            root.deleteRecursively()
        }
    }

    @Test
    fun installedBinaryIsCopiedAndExecutable() {
        val root = createTempDir(prefix = "bdinfo-bin")
        try {
            val packaged = File(root, "packaged").apply { writeBytes(byteArrayOf(1, 2, 3, 4)) }
            val files = File(root, "files").apply { mkdirs() }
            val installed = BdinfoSourceReport.installedBinary(packaged, files)
            assertEquals(File(files, "bdinfo-rs"), installed)
            assertTrue(installed.canExecute())
            assertEquals(4, installed.length())
        } finally {
            root.deleteRecursively()
        }
    }
}
