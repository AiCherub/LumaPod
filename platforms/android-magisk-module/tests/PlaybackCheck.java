// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.magisk;

import android.media.AudioAttributes;
import android.media.AudioFormat;
import android.media.AudioTrack;

// Device-only smoke test. Not included in the installed APK. Use at low volume.
public final class PlaybackCheck {
    public static void main(String[] args) throws Exception {
        Playback.shellContext();
        int usage = Integer.parseInt(args[0]);
        short[] pcm = new short[48000];
        for (int i=0; i<pcm.length/2; i++) {
            double envelope = Math.min(1, Math.min(i, pcm.length/2-i)/1200.0);
            pcm[2*i] = pcm[2*i+1] = (short)(1200*envelope*Math.sin(2*Math.PI*440*i/48000));
        }
        AudioTrack track = new AudioTrack.Builder()
                .setAudioAttributes(new AudioAttributes.Builder().setUsage(usage).build())
                .setAudioFormat(new AudioFormat.Builder().setSampleRate(48000)
                        .setChannelMask(AudioFormat.CHANNEL_OUT_STEREO)
                        .setEncoding(AudioFormat.ENCODING_PCM_16BIT).build())
                .setBufferSizeInBytes(96000).setTransferMode(AudioTrack.MODE_STATIC).build();
        try {
            if (track.write(pcm,0,pcm.length)!=pcm.length) throw new IllegalStateException("short write");
            track.play();
            Thread.sleep(350);
            System.out.println("usage="+usage+" device="+track.getRoutedDevice());
            Thread.sleep(300);
        } finally {
            track.release();
        }
        System.exit(0);
    }
}
