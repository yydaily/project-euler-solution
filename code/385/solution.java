class Solver {
    static int gcd(int a, int b) {
        return b == 0 ? Math.abs(a) : gcd(b, a % b);
    }

    static long solve(long limit) {
        long total = 0;
        // Sort the primitive x-coordinates, with w determined by the centroid.
        for (int u = -7; u <= 7; ++u) {
            for (int v = u; v <= 7; ++v) {
                int w = -u-v;
                if (v > w || gcd(u, v) != 1) continue;
                int q = u*u + u*v + v*v;
                if (39 % q != 0) continue;
                int d = 39/q, width = Math.max(-u, w), height = w-u;
                int copies = (u == v || v == w) ? 1 : 2;
                // Each orbit of k^2 - 3*m^2 = d has one seed with k > 2*m.
                for (int seed = 0; seed*seed <= d; ++seed) {
                    long m = seed, k = (long) Math.sqrt(d + 3*m*m);
                    if (k <= 2*m || k*k - 3*m*m != d) continue;
                    while (k*width <= limit && m*height <= limit) {
                        total += copies * 3*q*k*m;
                        long next = 2*k + 3*m;
                        m = k + 2*m;
                        k = next;
                    }
                }
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000));
    }
}
