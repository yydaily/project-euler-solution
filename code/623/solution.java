class Solver {
    static long solve(int n) {
        final int mod = 1000000007;
        long[] inner = new long[n+1];
        for (int depth = (n-1)/5; depth >= 0; --depth) {
            long[] row = new long[n+1];
            row[1] = depth;
            for (int size = 4; size <= n-5*depth; ++size) {
                long ways = size >= 6 ? inner[size-5] : 0;
                int s = size-2;
                for (int left = 1; 2*left <= s; ++left) {
                    long term = row[left]*row[s-left];
                    ways += 2*left == s ? term : 2*term;
                    // Four doubled products still fit in a signed 64-bit integer.
                    if (left%4 == 0) ways %= mod;
                }
                row[size] = ways % mod;
            }
            inner = row;
        }
        long total = 0;
        for (long v : inner) total += v;
        return total % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(2000));
    }
}
