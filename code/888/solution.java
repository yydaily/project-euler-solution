class Solver {
    static final long mod = 912491249;

    static long inverse(long a) {
        long b = mod, x = 1, y = 0;
        while (b != 0) {
            long q = a / b, r = a % b, z = x - q*y;
            a = b;
            b = r;
            x = y;
            y = z;
        }
        if (a != 1) throw new IllegalStateException("noninvertible scale");
        return (x + mod) % mod;
    }

    static long solve(int n, int m) {
        final int start = 323, period = 2*79*70, end = 2*(start+period);
        int[] g = new int[end], seen = new int[16], moves = {1,2,4,9};
        for (int i = 1; i < end; ++i) {
            for (int d : moves)
                if (i >= d) seen[g[i-d]] = i;
            for (int j = 1; j <= i/2; ++j) seen[g[j] ^ g[i-j]] = i;
            int x = 0;
            while (x < 16 && seen[x] == i) ++x;
            if (x == 16 || (i >= start+period && x != g[i-period]))
                throw new IllegalStateException("period check failed");
            g[i] = x;
        }
        long[] count = new long[16];
        for (int i = 1; i <= n && i < start+period; ++i)
            count[g[i]] += i < start ? 1 : 1 + (n-i)/period;

        long total = 0, scale = 16;
        for (int j = 1; j <= m; ++j) scale = scale * j % mod;
        for (int mask = 0; mask < 16; ++mask) {
            long bias = 0;
            for (int x = 0; x < 16; ++x)
                bias += Integer.bitCount(mask & x) % 2 == 0 ? count[x] : -count[x];
            long prev = 0, cur = 1;
            for (long j = 0; j < m; ++j) {
                long next = ((bias+mod) * cur + j*(n+j-1) % mod * prev) % mod;
                prev = cur;
                cur = next;
            }
            total = (total + cur) % mod;
        }
        return total * inverse(scale) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(12491249, 1249));
    }
}
