class Solver {
    public static void main(String[] args) {
        int limit = 2000, block = 1 << 15;
        int mod = 987898789, period = mod - 1;
        int[] low = new int[block + 2];
        low[1] = 1;
        for (int i = 2; i <= block + 1; i++)
            low[i] = (int) ((10L * low[i - 1] + low[i - 2]) % mod);

        // At multiples of block store U_n and U_(n+1).
        int[] high = new int[period / block + 1];
        int[] next = new int[period / block + 1];
        next[0] = 1;
        for (int i = 1; i <= period / block; i++) {
            long a = high[i - 1], b = next[i - 1];
            high[i] = (int) ((a * low[block - 1] + b * low[block]) % mod);
            next[i] = (int) ((a * low[block] + b * low[block + 1]) % mod);
        }

        int[] ways = new int[limit + 1];
        int mixed = limit * limit;
        for (int d = limit; d >= 1; d--) {
            int odd = (limit / d + 1) / 2;
            ways[d] = odd * odd;
            for (int j = 3 * d; j <= limit; j += 2 * d) ways[d] -= ways[j];
            mixed -= ways[d];
        }
        long total = (long) mixed * (10 * ((limit + 1) / 2) + limit / 2);
        for (int c = 1; c <= limit; c++) {
            long power = 1;
            for (int d = 1; d <= limit; d++) {
                power = power * c % period;
                int i = (int) power / block, j = (int) power % block;
                long term = ((long) high[i] * low[j] + (long) next[i] * low[j + 1]) % mod;
                total += ways[d] * term % mod;
            }
        }
        System.out.println(total % mod);
    }
}
