class Solver {
    static long solve(long n) {
        final long mod = 1000000007;
        int r = (int) Math.sqrt(n);
        int size = r + (int) (n / (r + 1));
        long[] ways = new long[size + 1], lengths = new long[size + 1];
        for (long d = r; d >= 2; --d) {
            for (int y = (int)d; y <= r/d; ++y) {
                long single = y - d + 1;
                long dw = single + ways[y];
                long dl = 2*single + ways[y] + lengths[y];
                int end = Math.min(r+1, (int)((y+1)*d));
                for (int i = (int)(y*d); i < end; ++i) {
                    ways[i] += dw;
                    lengths[i] += dl;
                }
            }
            for (int q = (int)Math.min((long)(size-r), n/(d*d)); q > 0; --q) {
                int i = size + 1 - q;
                long denom = q*d;
                long y = n/denom;
                int j = (int)(y <= r ? y : size + 1 - denom);
                long single = y - d + 1;
                ways[i] += single + ways[j];
                lengths[i] += 2 * single + ways[j] + lengths[j];
            }
        }
        long k = n % mod;
        long result = k * k + ways[size] % mod * (k + 1) - lengths[size];
        return (result % mod + mod) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000000L));
    }
}
