// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.ui.components

import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.PathFillType
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.graphics.vector.path
import androidx.compose.ui.unit.dp

/**
 * Lightweight Material Design vector icons avoiding the 25MB material-icons-extended AAR.
 */
object LumaIcons {
    private fun vector(name: String, block: ImageVector.Builder.() -> Unit): ImageVector {
        return ImageVector.Builder(
            name = name,
            defaultWidth = 24.dp,
            defaultHeight = 24.dp,
            viewportWidth = 24f,
            viewportHeight = 24f
        ).apply(block).build()
    }

    val Speaker: ImageVector by lazy {
        vector("Speaker") {
            path(
                stroke = SolidColor(Color.Black),
                strokeLineWidth = 2f,
                strokeLineCap = StrokeCap.Round,
                strokeLineJoin = StrokeJoin.Round
            ) {
                moveTo(6f, 4f); lineTo(18f, 4f); curveTo(19.1f, 4f, 20f, 4.9f, 20f, 6f)
                lineTo(20f, 18f); curveTo(20f, 19.1f, 19.1f, 20f, 18f, 20f)
                lineTo(6f, 20f); curveTo(4.9f, 20f, 4f, 19.1f, 4f, 18f)
                lineTo(4f, 6f); curveTo(4f, 4.9f, 4.9f, 4f, 6f, 4f); close()
                moveTo(12f, 10.5f); curveTo(14f, 10.5f, 15.5f, 12f, 15.5f, 14f)
                curveTo(15.5f, 16f, 14f, 17.5f, 12f, 17.5f)
                curveTo(10f, 17.5f, 8.5f, 16f, 8.5f, 14f)
                curveTo(8.5f, 12f, 10f, 10.5f, 12f, 10.5f); close()
            }
            path(fill = SolidColor(Color.Black)) {
                moveTo(12f, 6.4f); curveTo(12.7f, 6.4f, 13.2f, 6.9f, 13.2f, 7.6f)
                curveTo(13.2f, 8.3f, 12.7f, 8.8f, 12f, 8.8f)
                curveTo(11.3f, 8.8f, 10.8f, 8.3f, 10.8f, 7.6f)
                curveTo(10.8f, 6.9f, 11.3f, 6.4f, 12f, 6.4f); close()
            }
        }
    }

    val SpeakerGroup: ImageVector by lazy {
        vector("SpeakerGroup") {
            path(
                stroke = SolidColor(Color.Black),
                strokeLineWidth = 2f,
                strokeLineCap = StrokeCap.Round,
                strokeLineJoin = StrokeJoin.Round
            ) {
                moveTo(8f, 3f); lineTo(18f, 3f); curveTo(19.1f, 3f, 20f, 3.9f, 20f, 5f)
                lineTo(20f, 15f); curveTo(20f, 16.1f, 19.1f, 17f, 18f, 17f)
                lineTo(8f, 17f); curveTo(6.9f, 17f, 6f, 16.1f, 6f, 15f)
                lineTo(6f, 5f); curveTo(6f, 3.9f, 6.9f, 3f, 8f, 3f); close()
                moveTo(4f, 8f); lineTo(4f, 19f); curveTo(4f, 20.1f, 4.9f, 21f, 6f, 21f); lineTo(16f, 21f)
                moveTo(13f, 9.5f); curveTo(14.5f, 9.5f, 15.8f, 10.8f, 15.8f, 12.3f)
                curveTo(15.8f, 13.8f, 14.5f, 15f, 13f, 15f)
                curveTo(11.5f, 15f, 10.2f, 13.8f, 10.2f, 12.3f)
                curveTo(10.2f, 10.8f, 11.5f, 9.5f, 13f, 9.5f); close()
            }
        }
    }

    val GraphicEq: ImageVector by lazy {
        vector("GraphicEq") {
            path(
                stroke = SolidColor(Color.Black),
                strokeLineWidth = 2.2f,
                strokeLineCap = StrokeCap.Round
            ) {
                moveTo(4f, 10f); lineTo(4f, 14f)
                moveTo(8f, 6f); lineTo(8f, 18f)
                moveTo(12f, 3f); lineTo(12f, 21f)
                moveTo(16f, 7f); lineTo(16f, 17f)
                moveTo(20f, 10f); lineTo(20f, 14f)
            }
        }
    }

    val AutoAwesome: ImageVector by lazy {
        vector("AutoAwesome") {
            path(fill = SolidColor(Color.Black)) {
                moveTo(11f, 3f); lineTo(13.1f, 8.9f); lineTo(19f, 11f)
                lineTo(13.1f, 13.1f); lineTo(11f, 19f); lineTo(8.9f, 13.1f)
                lineTo(3f, 11f); lineTo(8.9f, 8.9f); close()
                moveTo(18.5f, 14f); lineTo(19.5f, 16.5f); lineTo(22f, 17.5f)
                lineTo(19.5f, 18.5f); lineTo(18.5f, 21f); lineTo(17.5f, 18.5f)
                lineTo(15f, 17.5f); lineTo(17.5f, 16.5f); close()
            }
        }
    }

    val MusicNote: ImageVector by lazy {
        vector("MusicNote") {
            path(fill = SolidColor(Color.Black)) {
                moveTo(12f, 3f); lineTo(12f, 13.55f)
                curveTo(11.41f, 13.21f, 10.73f, 13f, 10f, 13f)
                curveTo(7.79f, 13f, 6f, 14.79f, 6f, 17f)
                curveTo(6f, 19.21f, 7.79f, 21f, 10f, 21f)
                curveTo(12.21f, 21f, 14f, 19.21f, 14f, 17f)
                lineTo(14f, 7f); lineTo(18f, 7f); lineTo(18f, 3f); close()
            }
        }
    }

    val Album: ImageVector by lazy {
        vector("Album") {
            path(
                stroke = SolidColor(Color.Black),
                strokeLineWidth = 2f
            ) {
                moveTo(12f, 3f); curveTo(17f, 3f, 21f, 7f, 21f, 12f)
                curveTo(21f, 17f, 17f, 21f, 12f, 21f)
                curveTo(7f, 21f, 3f, 17f, 3f, 12f)
                curveTo(3f, 7f, 7f, 3f, 12f, 3f); close()
                moveTo(12f, 9f); curveTo(13.66f, 9f, 15f, 10.34f, 15f, 12f)
                curveTo(15f, 13.66f, 13.66f, 15f, 12f, 15f)
                curveTo(10.34f, 15f, 9f, 13.66f, 9f, 12f)
                curveTo(9f, 10.34f, 10.34f, 9f, 12f, 9f); close()
            }
        }
    }

    val Screen: ImageVector by lazy {
        vector("Screen") {
            path(
                stroke = SolidColor(Color.Black),
                strokeLineWidth = 2f,
                strokeLineCap = StrokeCap.Round,
                strokeLineJoin = StrokeJoin.Round
            ) {
                moveTo(4f, 5f); lineTo(20f, 5f); curveTo(21f, 5f, 21.5f, 5.5f, 21.5f, 6.5f)
                lineTo(21.5f, 15.5f); curveTo(21.5f, 16.5f, 21f, 17f, 20f, 17f)
                lineTo(4f, 17f); curveTo(3f, 17f, 2.5f, 16.5f, 2.5f, 15.5f)
                lineTo(2.5f, 6.5f); curveTo(2.5f, 5.5f, 3f, 5f, 4f, 5f); close()
                moveTo(8f, 20f); lineTo(16f, 20f)
                moveTo(12f, 17f); lineTo(12f, 20f)
            }
        }
    }

    val Palette: ImageVector by lazy {
        vector("Palette") {
            path(
                stroke = SolidColor(Color.Black),
                strokeLineWidth = 2f,
                strokeLineCap = StrokeCap.Round,
                strokeLineJoin = StrokeJoin.Round
            ) {
                moveTo(12f, 3f); curveTo(7f, 3f, 3f, 7f, 3f, 12f)
                curveTo(3f, 17f, 7f, 21f, 12f, 21f)
                curveTo(13.1f, 21f, 14f, 20.1f, 14f, 19f)
                curveTo(14f, 18.4f, 13.7f, 17.9f, 13.5f, 17.5f)
                curveTo(13.2f, 17f, 13.6f, 16f, 14.5f, 16f)
                lineTo(16.5f, 16f); curveTo(19f, 16f, 21f, 14f, 21f, 11.5f)
                curveTo(21f, 6.8f, 17f, 3f, 12f, 3f); close()
            }
            path(fill = SolidColor(Color.Black)) {
                moveTo(7.5f, 11f); curveTo(8.3f, 11f, 9f, 11.7f, 9f, 12.5f)
                curveTo(9f, 13.3f, 8.3f, 14f, 7.5f, 14f)
                curveTo(6.7f, 14f, 6f, 13.3f, 6f, 12.5f)
                curveTo(6f, 11.7f, 6.7f, 11f, 7.5f, 11f); close()
                moveTo(10.5f, 7f); curveTo(11.3f, 7f, 12f, 7.7f, 12f, 8.5f)
                curveTo(12f, 9.3f, 11.3f, 10f, 10.5f, 10f)
                curveTo(9.7f, 10f, 9f, 9.3f, 9f, 8.5f)
                curveTo(9f, 7.7f, 9.7f, 7f, 10.5f, 7f); close()
                moveTo(15.5f, 7.5f); curveTo(16.3f, 7.5f, 17f, 8.2f, 17f, 9f)
                curveTo(17f, 9.8f, 16.3f, 10.5f, 15.5f, 10.5f)
                curveTo(14.7f, 10.5f, 14f, 9.8f, 14f, 9f)
                curveTo(14f, 8.2f, 14.7f, 7.5f, 15.5f, 7.5f); close()
            }
        }
    }

    val Image: ImageVector by lazy {
        vector("Image") {
            path(
                stroke = SolidColor(Color.Black),
                strokeLineWidth = 2f,
                strokeLineCap = StrokeCap.Round,
                strokeLineJoin = StrokeJoin.Round
            ) {
                moveTo(5f, 4f); lineTo(19f, 4f); curveTo(20.1f, 4f, 21f, 4.9f, 21f, 6f)
                lineTo(21f, 18f); curveTo(21f, 19.1f, 20.1f, 20f, 19f, 20f)
                lineTo(5f, 20f); curveTo(3.9f, 20f, 3f, 19.1f, 3f, 18f)
                lineTo(3f, 6f); curveTo(3f, 4.9f, 3.9f, 4f, 5f, 4f); close()
                moveTo(4f, 16.5f); lineTo(9f, 11.5f); lineTo(13.5f, 16f); lineTo(16.5f, 13f); lineTo(20.5f, 17f)
            }
            path(fill = SolidColor(Color.Black)) {
                moveTo(9f, 7.5f); curveTo(9.8f, 7.5f, 10.5f, 8.2f, 10.5f, 9f)
                curveTo(10.5f, 9.8f, 9.8f, 10.5f, 9f, 10.5f)
                curveTo(8.2f, 10.5f, 7.5f, 9.8f, 7.5f, 9f)
                curveTo(7.5f, 8.2f, 8.2f, 7.5f, 9f, 7.5f); close()
            }
        }
    }

    val Power: ImageVector by lazy {
        vector("Power") {
            path(
                stroke = SolidColor(Color.Black),
                strokeLineWidth = 2.2f,
                strokeLineCap = StrokeCap.Round
            ) {
                moveTo(12f, 3f); lineTo(12f, 12f)
                moveTo(7.5f, 5.8f); curveTo(5.2f, 7.3f, 4f, 9.8f, 4f, 12.5f)
                curveTo(4f, 16.9f, 7.6f, 20.5f, 12f, 20.5f)
                curveTo(16.4f, 20.5f, 20f, 16.9f, 20f, 12.5f)
                curveTo(20f, 9.8f, 18.8f, 7.3f, 16.5f, 5.8f)
            }
        }
    }

    val Lightbulb: ImageVector by lazy {
        vector("Lightbulb") {
            path(
                stroke = SolidColor(Color.Black),
                strokeLineWidth = 2f,
                strokeLineCap = StrokeCap.Round,
                strokeLineJoin = StrokeJoin.Round
            ) {
                moveTo(9f, 18f); lineTo(15f, 18f)
                moveTo(10f, 21f); lineTo(14f, 21f)
                moveTo(9f, 15f); curveTo(6.8f, 13.7f, 6f, 11.4f, 6f, 9.5f)
                curveTo(6f, 6.2f, 8.7f, 3.5f, 12f, 3.5f)
                curveTo(15.3f, 3.5f, 18f, 6.2f, 18f, 9.5f)
                curveTo(18f, 11.4f, 17.2f, 13.7f, 15f, 15f); close()
            }
        }
    }

    val VolumeUp: ImageVector by lazy {
        vector("VolumeUp") {
            path(
                stroke = SolidColor(Color.Black),
                strokeLineWidth = 2f,
                strokeLineCap = StrokeCap.Round,
                strokeLineJoin = StrokeJoin.Round
            ) {
                moveTo(4f, 9f); lineTo(8f, 9f); lineTo(13f, 5f); lineTo(13f, 19f); lineTo(8f, 15f); lineTo(4f, 15f); close()
                moveTo(16.5f, 8.5f); curveTo(17.8f, 9.8f, 17.8f, 14.2f, 16.5f, 15.5f)
                moveTo(19f, 6f); curveTo(21.5f, 8.5f, 21.5f, 15.5f, 19f, 18f)
            }
        }
    }

    val VolumeOff: ImageVector by lazy {
        vector("VolumeOff") {
            path(
                stroke = SolidColor(Color.Black),
                strokeLineWidth = 2f,
                strokeLineCap = StrokeCap.Round,
                strokeLineJoin = StrokeJoin.Round
            ) {
                moveTo(4f, 9f); lineTo(8f, 9f); lineTo(13f, 5f); lineTo(13f, 19f); lineTo(8f, 15f); lineTo(4f, 15f); close()
                moveTo(16.5f, 9.5f); lineTo(21f, 14.5f)
                moveTo(21f, 9.5f); lineTo(16.5f, 14.5f)
            }
        }
    }

    val Remove: ImageVector by lazy {
        vector("Remove") {
            path(
                stroke = SolidColor(Color.Black),
                strokeLineWidth = 2.4f,
                strokeLineCap = StrokeCap.Round
            ) {
                moveTo(5f, 12f); lineTo(19f, 12f)
            }
        }
    }

    val Link: ImageVector by lazy {
        vector("Link") {
            path(
                stroke = SolidColor(Color.Black),
                strokeLineWidth = 2f,
                strokeLineCap = StrokeCap.Round,
                strokeLineJoin = StrokeJoin.Round
            ) {
                moveTo(10f, 13f); curveTo(8.5f, 13f, 7f, 13f, 6f, 12f)
                curveTo(4.5f, 10.5f, 4.5f, 8f, 6f, 6.5f)
                lineTo(8.5f, 4f); curveTo(10f, 2.5f, 12.5f, 2.5f, 14f, 4f)
                moveTo(14f, 11f); curveTo(15.5f, 11f, 17f, 11f, 18f, 12f)
                curveTo(19.5f, 13.5f, 19.5f, 16f, 18f, 17.5f)
                lineTo(15.5f, 20f); curveTo(14f, 21.5f, 11.5f, 21.5f, 10f, 20f)
                moveTo(9.5f, 14.5f); lineTo(14.5f, 9.5f)
            }
        }
    }

    val LinkOff: ImageVector by lazy {
        vector("LinkOff") {
            path(
                stroke = SolidColor(Color.Black),
                strokeLineWidth = 2.2f,
                strokeLineCap = StrokeCap.Round
            ) {
                moveTo(5f, 5f); lineTo(19f, 19f)
                moveTo(19f, 5f); lineTo(5f, 19f)
            }
        }
    }

    val Battery: ImageVector by lazy {
        vector("Battery") {
            path(
                stroke = SolidColor(Color.Black),
                strokeLineWidth = 2f,
                strokeLineCap = StrokeCap.Round,
                strokeLineJoin = StrokeJoin.Round
            ) {
                moveTo(7f, 5f); lineTo(17f, 5f); lineTo(17f, 20f); lineTo(7f, 20f); close()
                moveTo(10f, 3f); lineTo(14f, 3f)
                moveTo(12.5f, 9f); lineTo(10f, 13f); lineTo(12.5f, 13f); lineTo(11.5f, 16.5f); lineTo(14f, 12.5f); lineTo(11.5f, 12.5f); close()
            }
        }
    }

    val Description: ImageVector by lazy {
        vector("Description") {
            path(
                stroke = SolidColor(Color.Black),
                strokeLineWidth = 2f,
                strokeLineCap = StrokeCap.Round,
                strokeLineJoin = StrokeJoin.Round
            ) {
                moveTo(6f, 3f); lineTo(14f, 3f); lineTo(19f, 8f); lineTo(19f, 21f); lineTo(6f, 21f); close()
                moveTo(9f, 12f); lineTo(16f, 12f)
                moveTo(9f, 16f); lineTo(14f, 16f)
            }
        }
    }

    val Help: ImageVector by lazy {
        vector("Help") {
            path(
                stroke = SolidColor(Color.Black),
                strokeLineWidth = 2f,
                strokeLineCap = StrokeCap.Round,
                strokeLineJoin = StrokeJoin.Round
            ) {
                moveTo(12f, 3f); curveTo(17f, 3f, 21f, 7f, 21f, 12f)
                curveTo(21f, 17f, 17f, 21f, 12f, 21f)
                curveTo(7f, 21f, 3f, 17f, 3f, 12f)
                curveTo(3f, 7f, 7f, 3f, 12f, 3f); close()
                moveTo(9.5f, 9.5f); curveTo(9.5f, 8f, 10.6f, 7f, 12f, 7f)
                curveTo(13.4f, 7f, 14.5f, 8f, 14.5f, 9.3f)
                curveTo(14.5f, 10.5f, 13.5f, 11.2f, 12.4f, 11.8f)
                curveTo(12.1f, 12f, 12f, 12.5f, 12f, 13.5f)
            }
            path(fill = SolidColor(Color.Black)) {
                moveTo(12f, 16f); curveTo(12.6f, 16f, 13f, 16.4f, 13f, 17f)
                curveTo(13f, 17.6f, 12.6f, 18f, 12f, 18f)
                curveTo(11.4f, 18f, 11f, 17.6f, 11f, 17f)
                curveTo(11f, 16.4f, 11.4f, 16f, 12f, 16f); close()
            }
        }
    }

    val Info: ImageVector by lazy {
        vector("Info") {
            path(
                stroke = SolidColor(Color.Black),
                strokeLineWidth = 2f,
                strokeLineCap = StrokeCap.Round,
                strokeLineJoin = StrokeJoin.Round
            ) {
                moveTo(12f, 3f); curveTo(17f, 3f, 21f, 7f, 21f, 12f)
                curveTo(21f, 17f, 17f, 21f, 12f, 21f)
                curveTo(7f, 21f, 3f, 17f, 3f, 12f)
                curveTo(3f, 7f, 7f, 3f, 12f, 3f); close()
                moveTo(12f, 11f); lineTo(12f, 16.5f)
            }
            path(fill = SolidColor(Color.Black)) {
                moveTo(12f, 7.2f); curveTo(12.65f, 7.2f, 13.15f, 7.7f, 13.15f, 8.35f)
                curveTo(13.15f, 9f, 12.65f, 9.5f, 12f, 9.5f)
                curveTo(11.35f, 9.5f, 10.85f, 9f, 10.85f, 8.35f)
                curveTo(10.85f, 7.7f, 11.35f, 7.2f, 12f, 7.2f); close()
            }
        }
    }

    val OpenInNew: ImageVector by lazy {
        vector("OpenInNew") {
            path(
                stroke = SolidColor(Color.Black),
                strokeLineWidth = 2f,
                strokeLineCap = StrokeCap.Round,
                strokeLineJoin = StrokeJoin.Round
            ) {
                moveTo(14f, 4f); lineTo(20f, 4f); lineTo(20f, 10f)
                moveTo(10.5f, 13.5f); lineTo(20f, 4f)
                moveTo(18f, 13.5f); lineTo(18f, 18.5f); curveTo(18f, 19.6f, 17.1f, 20.5f, 16f, 20.5f)
                lineTo(5.5f, 20.5f); curveTo(4.4f, 20.5f, 3.5f, 19.6f, 3.5f, 18.5f)
                lineTo(3.5f, 8f); curveTo(3.5f, 6.9f, 4.4f, 6f, 5.5f, 6f); lineTo(10.5f, 6f)
            }
        }
    }

    val Language: ImageVector by lazy {
        vector("Language") {
            path(
                stroke = SolidColor(Color.Black),
                strokeLineWidth = 2f,
                strokeLineCap = StrokeCap.Round,
                strokeLineJoin = StrokeJoin.Round
            ) {
                // Outer globe circle
                moveTo(12f, 3f); curveTo(16.97f, 3f, 21f, 7.03f, 21f, 12f)
                curveTo(21f, 16.97f, 16.97f, 21f, 12f, 21f)
                curveTo(7.03f, 21f, 3f, 16.97f, 3f, 12f)
                curveTo(3f, 7.03f, 7.03f, 3f, 12f, 3f); close()
                // Equator
                moveTo(3.5f, 12f); lineTo(20.5f, 12f)
                // Meridian ellipse
                moveTo(12f, 3f); curveTo(14.5f, 5.7f, 15.8f, 8.7f, 15.8f, 12f)
                curveTo(15.8f, 15.3f, 14.5f, 18.3f, 12f, 21f)
                curveTo(9.5f, 18.3f, 8.2f, 15.3f, 8.2f, 12f)
                curveTo(8.2f, 8.7f, 9.5f, 5.7f, 12f, 3f); close()
            }
        }
    }

    val ChevronRight: ImageVector by lazy {
        vector("ChevronRight") {
            path(
                stroke = SolidColor(Color.Black),
                strokeLineWidth = 2.2f,
                strokeLineCap = StrokeCap.Round,
                strokeLineJoin = StrokeJoin.Round
            ) {
                moveTo(9.5f, 6f); lineTo(15.5f, 12f); lineTo(9.5f, 18f)
            }
        }
    }
}
