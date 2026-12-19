// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.magisk;

// Read-only device probe. No pixels or colors are printed or saved.
public final class SystemLinkCheck {
    public static void main(String[] args) throws Exception {
        SystemLink link=new SystemLink(Playback.shellContext());
        System.out.println("STREAM_MUSIC="+link.volume(SystemLink.READ_VOLUME));
        DisplaySample display=new DisplaySample();
        for(int i=0;i<3;i++){
            long start=android.os.SystemClock.elapsedRealtime();
            byte[] rgb=display.read();
            int visible=0;
            for(byte c:rgb) if ((c&255)>16) visible++;
            System.out.println("RGB bytes="+rgb.length+", visible="+(visible>0)+", ms="+(android.os.SystemClock.elapsedRealtime()-start));
        }
        System.exit(0);
    }
}
