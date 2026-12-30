class Solver {
    static int count(short[] reps, int t) {
        // Removing factors of 2 preserves the number of representations.
        t >>= Integer.numberOfTrailingZeros(t);
        return t % 4 == 1 ? reps[t / 4] : 0;
    }

    static long solve(int k) {
        int r = 1;
        for (int i = 0; i < k; ++i) r *= 5;
        // Each odd sum of two squares is 1 mod 4. Enumerate odd x and even y.
        short[] reps = new short[r / 2 + 1];
        for (int x = 1; x * x <= 2 * r; x += 2) {
            ++reps[x * x / 4];
            for (int y = 2; x * x + y * y <= 2 * r; y += 2)
                reps[(x * x + y * y) / 4] += 2;
        }

        long total = r;
        for (int z = 1; z < r; ++z) {
            int ways = count(reps, r - z) * count(reps, r + z);
            if (ways == 0) continue;
            // The only shared odd prime is 5, with equal exponents.
            int e = 0;
            for (int t = z; t % 5 == 0; t /= 5) ++e;
            ways = ways / ((e + 1) * (e + 1)) * (2 * e + 1);
            total += 4L * z * ways;
        }
        return 6 * (1L << k) * total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10));
    }
}
