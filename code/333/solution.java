class Solver {
    static long solve(int limit) {
        byte[] ways = new byte[limit];
        ways[0] = 1;
        for (int three = 1; three < limit; three *= 3) {
            // Every destination exceeds its source, so read sources in reverse.
            for (int s = (limit - 1 - three) / 2; s >= 0; --s) {
                if (ways[s] == 0) continue;
                for (int sum = three + 2 * s; sum < limit; sum *= 2)
                    ways[sum] = (byte) Math.min(2, ways[sum] + ways[s]);
            }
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
