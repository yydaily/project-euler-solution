class Solver {
    static final long mod = 989898989;
    static final long inv3 = (mod+1)/3, inv6 = (mod+1)/6;

    static long triangle(long n) {
        return n > 0 ? n*(n+1)/2 : 0;
    }

    static long solve(int m) {
        long[] inv = new long[m/2+2], ways = new long[m+2], excess = new long[m+2];
        inv[1] = 1;
        for (int k = 2; k <= m/2; ++k)
            inv[k] = mod - mod/k * inv[(int)(mod%k)] % mod;

        // W[2k] comes from two adjacent diagonal coefficients.
        long prev = 0, curr = 1;
        for (int k = 1; k <= m/2; ++k) {
            long next = (10*(2*k-1)*curr - 64*(k-1)*prev) % mod * inv[k] % mod;
            ways[2*k] = (next - 4*curr) % mod * inv6 % mod;
            if (k >= 2)
                ways[2*k-1] = (ways[2*k] - 4*ways[2*k-2]) % mod * inv3 % mod;
            prev = curr;
            curr = next;
        }

        long total = 0, mixed = 0;
        long[] base = new long[2];
        for (int u = 1; u < m; ++u) {
            total = (2*total + triangle(u)) % mod;
            for (int c = 0; c <= 1; ++c)
                base[c] = (2*base[c] + 2*triangle(u-c) + (long)u*u) % mod;
            excess[u+1] = (2*excess[u-1] + triangle(u-1)) % mod;
            int s = m-1-u, c = 1 - s%2;
            mixed = (mixed + ways[s]*(base[c] - excess[u+c])) % mod;
        }
        return (6*(total + mixed) % mod + mod) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(9898));
    }
}
