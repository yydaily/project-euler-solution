class Solver {
    static long solve(long n, int m) {
        long full = n / (6 * m);
        int tail = (int) (n % (6 * m));
        long[] counts = new long[m];
        counts[0] = 1;
        int prefix = 0;
        for (int k = 0; k < m && (full > 0 || 6 * k < tail); ++k) {
            int block[] = {4*k + 1, 3*k + 1, k, 6*k + 3, k, 3*k + 3};
            for (int j = 0; j < 6; ++j) {
                prefix = (prefix + block[j]) % m;
                counts[prefix] += full + (6 * k + j < tail ? 1 : 0);
            }
        }
        long total = 0;
        for (long c : counts) total += c * (c - 1) / 2;
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000L, 1000000));
    }
}
