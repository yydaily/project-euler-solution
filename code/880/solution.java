class Solver {
    static final long mod = 1031L * 1031 * 1031 + 2;

    static long solve(long n) {
        int bound = 1;
        while ((long)bound * bound * bound * bound <= 4*n) ++bound;
        boolean[] cube = new boolean[12*bound + 1];
        for (int i = 1; i*i*i <= 12*bound; ++i) cube[i*i*i] = true;

        int[] prime = new int[bound], excluded = new int[3*bound];
        for (int p = 2; p < bound; ++p) {
            if (prime[p] == 0) {
                for (int i = p; i < bound; i += p) prime[i] = p;
            }
        }

        long sum = 0;
        for (int start = 1; start <= 2; ++start) {
            int div = start*start;
            int limit = 3*bound-1;
            for (int b = start; b < bound; b += 2) {
                while (limit > 0) {
                    long u = b+4*limit;
                    if (b*u*u*u <= div*n) break;
                    --limit;
                }
                if (limit == 0) break;
                int last = Math.min(limit, 2*b+bound-1);
                // Tag excluded multiples with b, so no clearing pass is needed.
                for (int d = b; d > 1; ) {
                    int p = prime[d];
                    for (int i = p; i <= last; i += p) excluded[i] = b;
                    while (d % p == 0) d /= p;
                }
                for (int a = 1; a <= last; ++a) {
                    if (excluded[a] == b) continue;
                    long u = b + 4*a, v = Math.abs(a - 2*b);
                    long x = b*u*u*u / div;
                    long y = 4L*a*v*v*v / div;
                    if (y == 0 || y > n) continue;
                    if (div == 1 ? cube[b] && cube[4*a] : cube[2*b] && cube[a]) continue;

                    long q = n / Math.max(x, y);
                    long t = (long)Math.sqrt(q);
                    while ((t+1)*(t+1) <= q) ++t;
                    while (t*t > q) --t;
                    long h = t*(t+1)/2, k = 2*t+1;
                    if (k % 3 == 0) k /= 3;
                    else h /= 3;
                    sum = (sum + (x+y) % mod * (h % mod * k % mod)) % mod;
                }
            }
        }
        return sum;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000L));
    }
}
