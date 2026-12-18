class Solver {
    static int winning(int limit) {
        final int start = 64;
        final int size = 4 * start + 2;
        int[] grundy = new int[size], seen = new int[2 * size];
        for (int n = 2; n < size; ++n) {
            for (int i = 0; i < n / 2; ++i)
                seen[grundy[i] ^ grundy[n - 2 - i]] = n;
            while (seen[grundy[n]] == n)
                ++grundy[n];
        }

        // This finite check implies periodicity for all larger n by induction.
        for (int period = 1; period <= start; ++period) {
            boolean valid = true;
            for (int i = start; i < 2 * start + period + 2; ++i) {
                if (grundy[i] != grundy[i + period]) {
                    valid = false;
                    break;
                }
            }
            if (!valid)
                continue;
            int result = 0;
            for (int i = 1; i < start && i <= limit; ++i)
                if (grundy[i] != 0)
                    ++result;
            for (int i = start; i < start + period && i <= limit; ++i)
                if (grundy[i] != 0)
                    result += 1 + (limit - i) / period;
            return result;
        }
        throw new IllegalStateException("No verified period");
    }

    public static void main(String[] args) {
        System.out.println(winning(1000000));
    }
}
