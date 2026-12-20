class Solver {
    static long solve(long n) {
        final long mod = 1000000007;
        int r = (int) Math.sqrt(n);
        int size = r + (int) (n / (r + 1));
        long[] ways = new long[size + 1], lengths = new long[size + 1];
        for (long d = r; d >= 2; --d) {
            int first = (int) (d * d <= r ? d * d : size + 1 - n / (d * d));
            for (int i = first; i <= size; ++i) {
                long x = i <= r ? i : n / (size + 1 - i);
                long y = x / d;
                int j = (int) (y <= r ? y : size + 1 - n / y);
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
