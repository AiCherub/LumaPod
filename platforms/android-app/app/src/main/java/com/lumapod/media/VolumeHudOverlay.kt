// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.media

import android.animation.Animator
import android.animation.AnimatorListenerAdapter
import android.animation.ValueAnimator
import android.annotation.SuppressLint
import android.content.Context
import android.content.res.Configuration
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Outline
import android.graphics.Paint
import android.graphics.Path
import android.graphics.PixelFormat
import android.graphics.RectF
import android.os.Build
import android.os.Handler
import android.os.Looper
import android.util.Log
import android.view.Gravity
import android.view.MotionEvent
import android.view.View
import android.view.ViewOutlineProvider
import android.view.WindowManager
import android.view.animation.AccelerateInterpolator
import android.view.animation.DecelerateInterpolator
import androidx.core.content.ContextCompat
import com.lumapod.model.ThemeMode
import kotlin.math.roundToInt

/**
 * Android 14/15 native SystemUI-style vertical pill volume HUD docked snug against
 * the left edge of the screen. Rendered through the AccessibilityService's
 * TYPE_ACCESSIBILITY_OVERLAY window (no SYSTEM_ALERT_WINDOW permission needed),
 * strictly for non-root mode.
 */
class VolumeHudOverlay(
    private val context: Context,
    private val onVolumeScrubbed: (Double) -> Unit,
    private val onToggleMute: () -> Unit
) {
    enum class SpeakerGlyph {
        HOMEPOD,
        HOMEPOD_MINI
    }

    companion object {
        private const val TAG = "VolumeHudOverlay"
        private const val AUTO_DISMISS_MS = 2400L
        private const val SHOW_ANIM_MS = 170L
        private const val HIDE_ANIM_MS = 190L
    }

    private val mainHandler = Handler(Looper.getMainLooper())
    private val windowManager = context.getSystemService(WindowManager::class.java)

    private var hudView: NativeLeftVolumePillView? = null
    private var attached = false
    private var dismissing = false

    private val dismissRunnable = Runnable { animateOutAndRemove() }

    fun showOrUpdate(
        volumePercent: Double,
        themeMode: ThemeMode,
        dynamicColor: Boolean,
        speakerGlyph: SpeakerGlyph = SpeakerGlyph.HOMEPOD
    ) {
        val clamped = volumePercent.coerceIn(0.0, 100.0)
        if (Looper.myLooper() == Looper.getMainLooper()) {
            showOrUpdateOnMain(clamped, themeMode, dynamicColor, speakerGlyph)
        } else {
            mainHandler.post { showOrUpdateOnMain(clamped, themeMode, dynamicColor, speakerGlyph) }
        }
    }

    fun dismissImmediate() {
        if (Looper.myLooper() == Looper.getMainLooper()) {
            removeImmediatelyOnMain()
        } else {
            mainHandler.post { removeImmediatelyOnMain() }
        }
    }

    private fun showOrUpdateOnMain(
        volumePercent: Double,
        themeMode: ThemeMode,
        dynamicColor: Boolean,
        speakerGlyph: SpeakerGlyph
    ) {
        val wm = windowManager ?: return
        mainHandler.removeCallbacks(dismissRunnable)

        val existing = hudView
        if (existing != null && attached) {
            existing.applyPalette(resolvePalette(themeMode, dynamicColor))
            existing.setSpeakerGlyph(speakerGlyph)
            existing.setVolume(volumePercent, animate = true)
            if (dismissing) {
                dismissing = false
                existing.animate().cancel()
                existing.animate()
                    .translationX(0f)
                    .alpha(1f)
                    .setDuration(SHOW_ANIM_MS)
                    .setInterpolator(DecelerateInterpolator())
                    .setListener(null)
                    .start()
            }
            scheduleDismiss()
            return
        }

        val view = NativeLeftVolumePillView(
            context = context,
            onUserInteracting = { mainHandler.removeCallbacks(dismissRunnable) },
            onUserFinished = { scheduleDismiss() },
            onVolumeDragged = { v -> onVolumeScrubbed(v) },
            onMuteClicked = {
                onToggleMute()
                scheduleDismiss()
            }
        )
        view.applyPalette(resolvePalette(themeMode, dynamicColor))
        view.setSpeakerGlyph(speakerGlyph)
        view.setVolume(volumePercent, animate = false)

        val density = context.resources.displayMetrics.density
        val params = WindowManager.LayoutParams(
            WindowManager.LayoutParams.WRAP_CONTENT,
            WindowManager.LayoutParams.WRAP_CONTENT,
            WindowManager.LayoutParams.TYPE_ACCESSIBILITY_OVERLAY,
            WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE or
                WindowManager.LayoutParams.FLAG_NOT_TOUCH_MODAL or
                WindowManager.LayoutParams.FLAG_LAYOUT_IN_SCREEN,
            PixelFormat.TRANSLUCENT
        ).apply {
            gravity = Gravity.START or Gravity.CENTER_VERTICAL
            x = (10f * density).roundToInt()
            y = (-24f * density).roundToInt()
            title = "LumaPodVolumeHud"
        }

        try {
            view.alpha = 0f
            view.translationX = -26f * density
            wm.addView(view, params)
            hudView = view
            attached = true
            dismissing = false
            view.animate()
                .translationX(0f)
                .alpha(1f)
                .setDuration(SHOW_ANIM_MS)
                .setInterpolator(DecelerateInterpolator())
                .setListener(null)
                .start()
            scheduleDismiss()
        } catch (t: Throwable) {
            Log.w(TAG, "Failed to show volume HUD overlay: ${t.message}")
            hudView = null
            attached = false
        }
    }

    private fun scheduleDismiss() {
        mainHandler.removeCallbacks(dismissRunnable)
        mainHandler.postDelayed(dismissRunnable, AUTO_DISMISS_MS)
    }

    private fun animateOutAndRemove() {
        val view = hudView ?: return
        if (!attached || dismissing) return
        dismissing = true
        val density = context.resources.displayMetrics.density
        view.animate().cancel()
        view.animate()
            .translationX(-26f * density)
            .alpha(0f)
            .setDuration(HIDE_ANIM_MS)
            .setInterpolator(AccelerateInterpolator())
            .setListener(object : AnimatorListenerAdapter() {
                override fun onAnimationEnd(animation: Animator) {
                    if (dismissing) {
                        removeImmediatelyOnMain()
                    }
                }
            })
            .start()
    }

    private fun removeImmediatelyOnMain() {
        mainHandler.removeCallbacks(dismissRunnable)
        dismissing = false
        val view = hudView
        hudView = null
        if (view != null && attached) {
            attached = false
            view.animate().cancel()
            view.cancelValueAnimator()
            try {
                windowManager?.removeViewImmediate(view)
            } catch (_: Throwable) {
            }
        }
    }

    private data class HudPalette(
        val containerBg: Int,
        val containerStroke: Int,
        val trackBg: Int,
        val activeFill: Int,
        val activeHandle: Int,
        val iconActiveBg: Int,
        val iconMutedBg: Int,
        val iconActiveFg: Int,
        val iconMutedFg: Int,
        val labelColor: Int
    )

    private fun resolvePalette(themeMode: ThemeMode, dynamicColor: Boolean): HudPalette {
        val dark = when (themeMode) {
            ThemeMode.DARK -> true
            ThemeMode.LIGHT -> false
            ThemeMode.SYSTEM -> {
                val night = context.resources.configuration.uiMode and Configuration.UI_MODE_NIGHT_MASK
                night == Configuration.UI_MODE_NIGHT_YES
            }
        }
        if (dynamicColor && Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
            return try {
                if (dark) {
                    val bg = ContextCompat.getColor(context, android.R.color.system_neutral1_900)
                    val stroke = ContextCompat.getColor(context, android.R.color.system_neutral2_700)
                    val track = ContextCompat.getColor(context, android.R.color.system_neutral2_800)
                    val accent = ContextCompat.getColor(context, android.R.color.system_accent1_200)
                    val onAccent = ContextCompat.getColor(context, android.R.color.system_accent1_900)
                    val label = ContextCompat.getColor(context, android.R.color.system_neutral2_200)
                    HudPalette(
                        containerBg = withAlpha(bg, 244),
                        containerStroke = withAlpha(stroke, 110),
                        trackBg = track,
                        activeFill = accent,
                        activeHandle = withAlpha(onAccent, 140),
                        iconActiveBg = withAlpha(accent, 42),
                        iconMutedBg = withAlpha(track, 220),
                        iconActiveFg = accent,
                        iconMutedFg = label,
                        labelColor = label
                    )
                } else {
                    val bg = ContextCompat.getColor(context, android.R.color.system_neutral1_10)
                    val stroke = ContextCompat.getColor(context, android.R.color.system_neutral2_200)
                    val track = ContextCompat.getColor(context, android.R.color.system_neutral2_100)
                    val accent = ContextCompat.getColor(context, android.R.color.system_accent1_600)
                    val onAccent = ContextCompat.getColor(context, android.R.color.system_neutral1_0)
                    val label = ContextCompat.getColor(context, android.R.color.system_neutral2_700)
                    HudPalette(
                        containerBg = withAlpha(bg, 246),
                        containerStroke = withAlpha(stroke, 175),
                        trackBg = track,
                        activeFill = accent,
                        activeHandle = withAlpha(onAccent, 185),
                        iconActiveBg = withAlpha(accent, 30),
                        iconMutedBg = withAlpha(track, 220),
                        iconActiveFg = accent,
                        iconMutedFg = label,
                        labelColor = label
                    )
                }
            } catch (_: Throwable) {
                fallbackPalette(dark)
            }
        }
        return fallbackPalette(dark)
    }

    private fun fallbackPalette(dark: Boolean): HudPalette {
        return if (dark) {
            HudPalette(
                containerBg = Color.argb(244, 28, 25, 38),
                containerStroke = Color.argb(110, 96, 88, 122),
                trackBg = Color.rgb(46, 41, 61),
                activeFill = Color.rgb(196, 176, 255),
                activeHandle = Color.argb(140, 32, 20, 74),
                iconActiveBg = Color.argb(46, 196, 176, 255),
                iconMutedBg = Color.rgb(46, 41, 61),
                iconActiveFg = Color.rgb(196, 176, 255),
                iconMutedFg = Color.rgb(185, 178, 204),
                labelColor = Color.rgb(218, 212, 234)
            )
        } else {
            HudPalette(
                containerBg = Color.argb(246, 250, 248, 255),
                containerStroke = Color.argb(170, 210, 204, 224),
                trackBg = Color.rgb(233, 228, 244),
                activeFill = Color.rgb(98, 70, 234),
                activeHandle = Color.argb(190, 255, 255, 255),
                iconActiveBg = Color.argb(30, 98, 70, 234),
                iconMutedBg = Color.rgb(233, 228, 244),
                iconActiveFg = Color.rgb(98, 70, 234),
                iconMutedFg = Color.rgb(92, 86, 110),
                labelColor = Color.rgb(74, 68, 92)
            )
        }
    }

    private fun withAlpha(color: Int, alpha: Int): Int {
        return Color.argb(alpha.coerceIn(0, 255), Color.red(color), Color.green(color), Color.blue(color))
    }

    /**
     * Custom AOSP Material You vertical capsule slider view.
     */
    @SuppressLint("ViewConstructor")
    private class NativeLeftVolumePillView(
        context: Context,
        private val onUserInteracting: () -> Unit,
        private val onUserFinished: () -> Unit,
        private val onVolumeDragged: (Double) -> Unit,
        private val onMuteClicked: () -> Unit
    ) : View(context) {

        private val d = context.resources.displayMetrics.density

        private val pillWidth = (54f * d).roundToInt()
        private val pillHeight = (234f * d).roundToInt()
        private val outerPad = 4f * d // room for soft drop shadow outline

        private val pillRect = RectF()
        private val trackRect = RectF()
        private val fillRect = RectF()
        private val handleRect = RectF()
        private val muteRect = RectF()
        private val glyphOvalRect = RectF()
        private val glyphPath = Path()
        private val glyphDetailPath = Path()
        private val trackClipPath = Path()

        private var speakerGlyph: SpeakerGlyph = SpeakerGlyph.HOMEPOD
        private var displayedFraction = 0.5f
        private var targetVolume = 50.0
        private var fillAnimator: ValueAnimator? = null

        private var draggingTrack = false
        private var pressingMute = false
        private var lastEmittedInt = -1

        private var palette = HudPalette(
            containerBg = Color.DKGRAY,
            containerStroke = Color.GRAY,
            trackBg = Color.GRAY,
            activeFill = Color.WHITE,
            activeHandle = Color.DKGRAY,
            iconActiveBg = Color.GRAY,
            iconMutedBg = Color.GRAY,
            iconActiveFg = Color.WHITE,
            iconMutedFg = Color.LTGRAY,
            labelColor = Color.WHITE
        )

        private val bgPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply { style = Paint.Style.FILL }
        private val strokePaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
            style = Paint.Style.STROKE
            strokeWidth = 1f * d
        }
        private val trackPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply { style = Paint.Style.FILL }
        private val fillPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply { style = Paint.Style.FILL }
        private val handlePaint = Paint(Paint.ANTI_ALIAS_FLAG).apply { style = Paint.Style.FILL }
        private val iconBgPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply { style = Paint.Style.FILL }
        private val iconStrokePaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
            style = Paint.Style.STROKE
            strokeWidth = 1.85f * d
            strokeCap = Paint.Cap.ROUND
            strokeJoin = Paint.Join.ROUND
        }
        private val homePodStrokePaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
            style = Paint.Style.STROKE
            strokeWidth = 1.65f * d
            strokeCap = Paint.Cap.ROUND
            strokeJoin = Paint.Join.ROUND
        }
        private val homePodFillPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
            style = Paint.Style.FILL
        }

        init {
            elevation = 8f * d
            outlineProvider = object : ViewOutlineProvider() {
                override fun getOutline(view: View, outline: Outline) {
                    val left = outerPad.roundToInt()
                    val top = outerPad.roundToInt()
                    val right = (view.width - outerPad).roundToInt()
                    val bottom = (view.height - outerPad).roundToInt()
                    val r = (right - left) / 2f
                    outline.setRoundRect(left, top, right, bottom, r)
                }
            }
            clipToOutline = false
        }

        fun applyPalette(p: HudPalette) {
            palette = p
            bgPaint.color = p.containerBg
            strokePaint.color = p.containerStroke
            trackPaint.color = p.trackBg
            fillPaint.color = p.activeFill
            handlePaint.color = p.activeHandle
            invalidate()
        }

        fun setSpeakerGlyph(glyph: SpeakerGlyph) {
            if (speakerGlyph != glyph) {
                speakerGlyph = glyph
                invalidate()
            }
        }

        fun setVolume(volumePercent: Double, animate: Boolean) {
            targetVolume = volumePercent.coerceIn(0.0, 100.0)
            val targetFrac = (targetVolume / 100.0).toFloat().coerceIn(0f, 1f)
            fillAnimator?.cancel()
            if (!animate) {
                displayedFraction = targetFrac
                invalidate()
                return
            }
            fillAnimator = ValueAnimator.ofFloat(displayedFraction, targetFrac).apply {
                duration = 95L
                interpolator = DecelerateInterpolator()
                addUpdateListener { anim ->
                    displayedFraction = anim.animatedValue as Float
                    invalidate()
                }
                start()
            }
        }

        fun cancelValueAnimator() {
            fillAnimator?.cancel()
            fillAnimator = null
        }

        override fun onMeasure(widthMeasureSpec: Int, heightMeasureSpec: Int) {
            val totalW = pillWidth + (outerPad * 2f).roundToInt()
            val totalH = pillHeight + (outerPad * 2f).roundToInt()
            setMeasuredDimension(totalW, totalH)
        }

        override fun onSizeChanged(w: Int, h: Int, oldw: Int, oldh: Int) {
            super.onSizeChanged(w, h, oldw, oldh)
            pillRect.set(outerPad, outerPad, w - outerPad, h - outerPad)
            val cx = pillRect.centerX()

            val trackW = 34f * d
            val trackTop = pillRect.top + 38f * d
            val trackBottom = pillRect.bottom - 52f * d
            trackRect.set(cx - trackW / 2f, trackTop, cx + trackW / 2f, trackBottom)

            trackClipPath.reset()
            val trackRadius = trackW / 2f
            trackClipPath.addRoundRect(trackRect, trackRadius, trackRadius, Path.Direction.CW)

            val muteSize = 36f * d
            val muteCenterY = pillRect.bottom - 26f * d
            muteRect.set(
                cx - muteSize / 2f,
                muteCenterY - muteSize / 2f,
                cx + muteSize / 2f,
                muteCenterY + muteSize / 2f
            )
        }

        override fun onDraw(canvas: Canvas) {
            super.onDraw(canvas)
            val pillRadius = pillRect.width() / 2f

            // 1. Outer native-style vertical capsule container
            canvas.drawRoundRect(pillRect, pillRadius, pillRadius, bgPaint)
            canvas.drawRoundRect(pillRect, pillRadius, pillRadius, strokePaint)

            // 2. Minimalist HomePod glyph at top (matching native volume pill style)
            val muted = targetVolume < 0.5
            drawHomePodGlyph(canvas, pillRect.centerX(), pillRect.top + 20f * d, muted)

            // 3. Vertical rounded pill track + animated fill
            val trackRadius = trackRect.width() / 2f
            canvas.drawRoundRect(trackRect, trackRadius, trackRadius, trackPaint)

            if (displayedFraction > 0.004f) {
                val fillH = (trackRect.height() * displayedFraction).coerceAtLeast(trackRect.width() * 0.45f)
                val fillTop = (trackRect.bottom - fillH).coerceAtLeast(trackRect.top)
                fillRect.set(trackRect.left, fillTop, trackRect.right, trackRect.bottom)

                val save = canvas.save()
                canvas.clipPath(trackClipPath)
                canvas.drawRoundRect(fillRect, trackRadius * 0.72f, trackRadius * 0.72f, fillPaint)
                // Signature Android 14/15 subtle top handle dash inside active bar
                if (fillRect.height() >= 22f * d) {
                    val hw = 12f * d
                    val hh = 2.6f * d
                    val hy = fillRect.top + 7f * d
                    handleRect.set(
                        trackRect.centerX() - hw / 2f,
                        hy,
                        trackRect.centerX() + hw / 2f,
                        hy + hh
                    )
                    canvas.drawRoundRect(handleRect, hh / 2f, hh / 2f, handlePaint)
                }
                canvas.restoreToCount(save)
            }

            // 4. Bottom speaker / mute toggle button
            iconBgPaint.color = if (muted) palette.iconMutedBg else palette.iconActiveBg
            canvas.drawOval(muteRect, iconBgPaint)

            iconStrokePaint.color = if (muted) palette.iconMutedFg else palette.iconActiveFg
            drawSpeakerGlyph(canvas, muteRect.centerX(), muteRect.centerY(), muted)
        }

        private fun drawHomePodGlyph(canvas: Canvas, cx: Float, cy: Float, muted: Boolean) {
            val tint = if (muted) palette.iconMutedFg else palette.iconActiveFg
            val s = 0.90f * d // 24x24 vector coordinate space
            val ox = cx - 12f * s
            val oy = cy - 12f * s

            homePodStrokePaint.color = tint
            homePodFillPaint.color = tint
            glyphPath.reset()
            glyphDetailPath.reset()

            when (speakerGlyph) {
                SpeakerGlyph.HOMEPOD -> {
                    // Tall cylindrical HomePod outline in 24x24 space
                    homePodStrokePaint.strokeWidth = 1.75f * s
                    homePodStrokePaint.alpha = 255
                    glyphPath.moveTo(ox + 8.6f * s, oy + 2.6f * s)
                    glyphPath.lineTo(ox + 15.4f * s, oy + 2.6f * s)
                    glyphPath.cubicTo(
                        ox + 17.7f * s, oy + 2.6f * s,
                        ox + 19.0f * s, oy + 4.2f * s,
                        ox + 19.0f * s, oy + 6.8f * s
                    )
                    glyphPath.lineTo(ox + 19.0f * s, oy + 17.2f * s)
                    glyphPath.cubicTo(
                        ox + 19.0f * s, oy + 19.8f * s,
                        ox + 17.7f * s, oy + 21.4f * s,
                        ox + 15.2f * s, oy + 21.4f * s
                    )
                    glyphPath.lineTo(ox + 8.8f * s, oy + 21.4f * s)
                    glyphPath.cubicTo(
                        ox + 6.3f * s, oy + 21.4f * s,
                        ox + 5.0f * s, oy + 19.8f * s,
                        ox + 5.0f * s, oy + 17.2f * s
                    )
                    glyphPath.lineTo(ox + 5.0f * s, oy + 6.8f * s)
                    glyphPath.cubicTo(
                        ox + 5.0f * s, oy + 4.2f * s,
                        ox + 6.3f * s, oy + 2.6f * s,
                        ox + 8.6f * s, oy + 2.6f * s
                    )
                    glyphPath.close()
                    canvas.drawPath(glyphPath, homePodStrokePaint)

                    // Subtle recessed top touch-surface seam
                    homePodStrokePaint.strokeWidth = 1.45f * s
                    homePodStrokePaint.alpha = if (muted) 160 else 215
                    glyphDetailPath.moveTo(ox + 6.0f * s, oy + 6.2f * s)
                    glyphDetailPath.quadTo(ox + 12.0f * s, oy + 7.8f * s, ox + 18.0f * s, oy + 6.2f * s)
                    canvas.drawPath(glyphDetailPath, homePodStrokePaint)
                    homePodStrokePaint.alpha = 255

                    // Minimal top display center indicator
                    glyphOvalRect.set(
                        ox + (12.0f - 2.4f) * s,
                        oy + (4.6f - 0.75f) * s,
                        ox + (12.0f + 2.4f) * s,
                        oy + (4.6f + 0.75f) * s
                    )
                    homePodFillPaint.alpha = if (muted) 150 else 230
                    canvas.drawOval(glyphOvalRect, homePodFillPaint)
                    homePodFillPaint.alpha = 255
                }
                SpeakerGlyph.HOMEPOD_MINI -> {
                    // Plump spherical HomePod mini with smooth rounded bottom in 24x24 space
                    homePodStrokePaint.strokeWidth = 1.75f * s
                    homePodStrokePaint.alpha = 255
                    glyphPath.moveTo(ox + 6.9f * s, oy + 5.5f * s)
                    glyphPath.cubicTo(
                        ox + 3.9f * s, oy + 6.8f * s,
                        ox + 2.3f * s, oy + 9.7f * s,
                        ox + 2.3f * s, oy + 13.0f * s
                    )
                    glyphPath.cubicTo(
                        ox + 2.3f * s, oy + 17.4f * s,
                        ox + 5.6f * s, oy + 20.8f * s,
                        ox + 12.0f * s, oy + 20.8f * s
                    )
                    glyphPath.cubicTo(
                        ox + 18.4f * s, oy + 20.8f * s,
                        ox + 21.7f * s, oy + 17.4f * s,
                        ox + 21.7f * s, oy + 13.0f * s
                    )
                    glyphPath.cubicTo(
                        ox + 21.7f * s, oy + 9.7f * s,
                        ox + 20.1f * s, oy + 6.8f * s,
                        ox + 17.1f * s, oy + 5.5f * s
                    )
                    canvas.drawPath(glyphPath, homePodStrokePaint)

                    // Wide circular top touch display ellipse
                    homePodStrokePaint.strokeWidth = 1.65f * s
                    glyphOvalRect.set(
                        ox + (12.0f - 5.3f) * s,
                        oy + (5.7f - 1.85f) * s,
                        ox + (12.0f + 5.3f) * s,
                        oy + (5.7f + 1.85f) * s
                    )
                    canvas.drawOval(glyphOvalRect, homePodStrokePaint)

                    // Subtle top center touch indicator
                    glyphOvalRect.set(
                        ox + (12.0f - 2.1f) * s,
                        oy + (5.7f - 0.65f) * s,
                        ox + (12.0f + 2.1f) * s,
                        oy + (5.7f + 0.65f) * s
                    )
                    homePodFillPaint.alpha = if (muted) 150 else 220
                    canvas.drawOval(glyphOvalRect, homePodFillPaint)
                    homePodFillPaint.alpha = 255
                }
            }
        }

        private fun drawSpeakerGlyph(canvas: Canvas, cx: Float, cy: Float, muted: Boolean) {
            val s = 0.78f * d // scale from 24x24 vector space
            val ox = cx - 12f * s
            val oy = cy - 12f * s

            val body = Path().apply {
                moveTo(ox + 4f * s, oy + 9.2f * s)
                lineTo(ox + 8f * s, oy + 9.2f * s)
                lineTo(ox + 12.8f * s, oy + 5.2f * s)
                lineTo(ox + 12.8f * s, oy + 18.8f * s)
                lineTo(ox + 8f * s, oy + 14.8f * s)
                lineTo(ox + 4f * s, oy + 14.8f * s)
                close()
            }
            canvas.drawPath(body, iconStrokePaint)

            if (muted) {
                canvas.drawLine(ox + 16f * s, oy + 9.5f * s, ox + 20.5f * s, oy + 14.5f * s, iconStrokePaint)
                canvas.drawLine(ox + 20.5f * s, oy + 9.5f * s, ox + 16f * s, oy + 14.5f * s, iconStrokePaint)
            } else {
                val wave1 = Path().apply {
                    moveTo(ox + 16f * s, oy + 8.8f * s)
                    cubicTo(
                        ox + 17.5f * s, oy + 10.2f * s,
                        ox + 17.5f * s, oy + 13.8f * s,
                        ox + 16f * s, oy + 15.2f * s
                    )
                }
                canvas.drawPath(wave1, iconStrokePaint)
                if (displayedFraction >= 0.45f) {
                    val wave2 = Path().apply {
                        moveTo(ox + 18.7f * s, oy + 6.5f * s)
                        cubicTo(
                            ox + 21.1f * s, oy + 9f * s,
                            ox + 21.1f * s, oy + 15f * s,
                            ox + 18.7f * s, oy + 17.5f * s
                        )
                    }
                    canvas.drawPath(wave2, iconStrokePaint)
                }
            }
        }

        @SuppressLint("ClickableViewAccessibility")
        override fun onTouchEvent(event: MotionEvent): Boolean {
            val x = event.x
            val y = event.y
            when (event.actionMasked) {
                MotionEvent.ACTION_DOWN -> {
                    if (muteRect.contains(x, y)) {
                        pressingMute = true
                        onUserInteracting()
                        return true
                    }
                    if (x >= pillRect.left && x <= pillRect.right &&
                        y >= trackRect.top - 10f * d && y <= trackRect.bottom + 10f * d
                    ) {
                        draggingTrack = true
                        lastEmittedInt = -1
                        onUserInteracting()
                        updateFromTouchY(y)
                        return true
                    }
                    return false
                }
                MotionEvent.ACTION_MOVE -> {
                    if (draggingTrack) {
                        updateFromTouchY(y)
                        return true
                    }
                    return pressingMute
                }
                MotionEvent.ACTION_UP -> {
                    if (draggingTrack) {
                        draggingTrack = false
                        updateFromTouchY(y, forceEmit = true)
                        onUserFinished()
                        return true
                    }
                    if (pressingMute) {
                        pressingMute = false
                        if (muteRect.contains(x, y)) {
                            onMuteClicked()
                        } else {
                            onUserFinished()
                        }
                        return true
                    }
                    return false
                }
                MotionEvent.ACTION_CANCEL -> {
                    draggingTrack = false
                    pressingMute = false
                    onUserFinished()
                    return true
                }
            }
            return super.onTouchEvent(event)
        }

        private fun updateFromTouchY(y: Float, forceEmit: Boolean = false) {
            val frac = ((trackRect.bottom - y) / trackRect.height()).coerceIn(0f, 1f)
            fillAnimator?.cancel()
            displayedFraction = frac
            val volInt = (frac * 100f).roundToInt().coerceIn(0, 100)
            targetVolume = volInt.toDouble()
            invalidate()
            if (forceEmit || volInt != lastEmittedInt) {
                lastEmittedInt = volInt
                onVolumeDragged(volInt.toDouble())
            }
        }
    }
}
