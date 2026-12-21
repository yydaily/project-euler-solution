class Solver {
    static long solve(long rank) {
        final int digits = 18, limit = 9*digits;
        long[][] ways = new long[digits+1][limit+1];
        for (int s = 2; s <= limit; ++s) {
            ways[0][s] = 1;
            for (int d = 2; d*d <= s; ++d)
                if (s%d == 0) ways[0][s] = 0;
        }
        for (int r = 1; r <= digits; ++r)
            for (int s = 0; s+9*r <= limit; ++s)
                for (int d = 0; d < 10; ++d)
                    ways[r][s] += ways[r-1][s+d];

        if (rank < 1 || rank > ways[digits][0]) return -1;
        int sum = 0;
        long value = 0;
        for (int r = digits-1; r >= 0; --r) {
            for (int d = 0; d < 10; ++d) {
                long block = ways[r][sum+d];
                if (rank > block) rank -= block;
                else {
                    sum += d;
                    value = value*10+d;
                    break;
                }
            }
        }
        return value;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000000000000L));
    }
}
