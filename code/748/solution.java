class Solver {
    static long solve(long n) {
        long total = 0;
        for (long u = 1; 3*u*u*u*u <= n; ++u) {
            int first = 1 - (int)(u % 2), t = (int)u;
            boolean[] bad = new boolean[t];
            while (t % 2 == 0) t /= 2;
            for (int p = 3; t > 1; p += 2) {
                if (p*p > t) p = t;
                if (t % p != 0) continue;
                for (int v = first*p; v < u; v += 2*p) bad[v] = true;
                while (t % p == 0) t /= p;
            }
            for (long v = first; v < u; v += 2) {
                long c = u*u + v*v;
                if (3*c*c > n) break;
                if (bad[(int)v]) continue;
                long real = u*u - v*v, imag = 2*u*v;
                for (int sign = 1; sign >= -1; sign -= 2) {
                    if (v == 0 && sign < 0) continue;
                    long x = Math.abs(2*real - sign*3*imag);
                    long y = Math.abs(2*imag + sign*3*real);
                    if (x % 13 == 0 && y % 13 == 0) continue;
                    long a = Math.min(x, y), b = Math.max(x, y);
                    if (b * Math.max(a, c) <= n)
                        total = (total + (a+b)*c + a*b) % 1000000000;
                }
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%09d%n", solve(10000000000000000L));
    }
}
