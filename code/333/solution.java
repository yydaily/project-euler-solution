class Solver {
    static long solve(int limit) {
        int[] ways = new int[limit];
        ways[0] = 1;
        for (int three = 1; three < limit; three *= 3) {
            int[] next = ways.clone();
            for (int value = three, step = 2; value < limit; value *= 2, step *= 2) {
                // Every remaining term has a strictly larger exponent of two.
                for (int sum = value, i = 0; sum < limit; sum += step, ++i) {
                    next[sum] = Math.min(2, next[sum] + ways[i]);
                }
            }
            ways = next;
        }

        boolean[] composite = new boolean[limit];
        long total = 0;
        for (int p = 2; p < limit; ++p) {
            if (composite[p]) continue;
            if (ways[p] == 1) total += p;
            for (long j = 1L * p * p; j < limit; j += p) composite[(int) j] = true;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
