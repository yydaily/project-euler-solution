class Solver {
    public static void main(String[] args) {
        final int limit = 40_000_000;
        // Index i represents 2*i+1. Store any odd prime divisor of each composite.
        short[] weight = new short[limit / 2];
        for (int p = 3; p * p < limit; p += 2) {
            if (weight[p / 2] != 0) continue;
            for (int n = p * p; n < limit; n += 2 * p) weight[n / 2] = (short) p;
        }

        long total = 0;
        for (int n = 3; n < limit; n += 2) {
            int p = weight[n / 2];
            if (p != 0) {
                // Both smaller entries already hold additive weights.
                weight[n / 2] = (short) (weight[p / 2] + weight[n / p / 2]);
            } else {
                int a = Integer.numberOfTrailingZeros(n - 1);
                int odd = (n - 1) >> a;
                weight[n / 2] = (short) (a + weight[odd / 2]);
                if (weight[n / 2] + 2 == 25) total += n;
            }
        }
        System.out.println(total);
    }
}
