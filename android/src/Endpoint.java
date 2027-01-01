package com.nasticmc.apexhunter;

import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.net.HttpURLConnection;
import java.net.Proxy;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import java.util.Base64;

final class Endpoint {
    final String address;
    private final String auth;
    private volatile boolean legacy;

    Endpoint(String input, String password) {
        String host = input.trim().replaceFirst("(?i)^http://", "").replaceFirst("/$", "");
        if (!host.matches("[0-9]{1,3}(\\.[0-9]{1,3}){3}(:[0-9]{1,5})?"))
            throw new IllegalArgumentException();
        String[] pair = host.split(":");
        int port = pair.length == 2 ? Integer.parseInt(pair[1]) : 8777;
        String[] parts = pair[0].split("\\.");
        int[] ip = new int[4];
        for (int i = 0; i < 4; i++) {
            ip[i] = Integer.parseInt(parts[i]);
            if (ip[i] > 255 || !Integer.toString(ip[i]).equals(parts[i]))
                throw new IllegalArgumentException();
        }
        boolean lan = ip[0] == 10 || (ip[0] == 192 && ip[1] == 168) ||
            (ip[0] == 172 && ip[1] >= 16 && ip[1] <= 31);
        if (!lan || port < 1 || port > 65535) throw new IllegalArgumentException();
        address = pair[0] + ":" + port;
        auth = password.isEmpty() ? null : "Basic " + Base64.getEncoder()
            .encodeToString(("hunter:" + password).getBytes(StandardCharsets.UTF_8));
    }

    byte[] read() throws IOException {
        boolean old = legacy;
        HttpURLConnection conn = (HttpURLConnection) new URL("http://" + address +
            (old ? "/live" : "/dash/live")).openConnection(Proxy.NO_PROXY);
        try {
            conn.setUseCaches(false);
            conn.setInstanceFollowRedirects(false);
            conn.setConnectTimeout(450);
            conn.setReadTimeout(550);
            if (auth != null) conn.setRequestProperty("Authorization", auth);
            int status = conn.getResponseCode();
            if (status == 401) throw new SecurityException();
            if (!old && status == 404) {
                legacy = true;
                conn.disconnect();
                return read();
            }
            if (status != 200 || conn.getContentType() == null ||
                !conn.getContentType().startsWith("application/json")) throw new IOException();
            try (InputStream in = conn.getInputStream()) {
                ByteArrayOutputStream output = new ByteArrayOutputStream();
                byte[] buffer = new byte[8192];
                int n;
                while ((n = in.read(buffer)) != -1) {
                    if (output.size() + n > 2097152) throw new IOException();
                    output.write(buffer, 0, n);
                }
                return output.toByteArray();
            }
        } finally {
            conn.disconnect();
        }
    }
}
