class Solver {
    static long solve(int n) {
        final long mod = 10000000000000000L;
        long[] ways = new long[10];
        ways[0] = 1;
        for (int i = 1; i < n; ++i)
            for (int d = 1; d <= 9; ++d)
                ways[d] = (ways[d] + ways[d - 1]) % mod;

        long column = 0;
        for (int d = 1; d <= 9; ++d)
            column = (column + d * (2 * ways[d] + mod - (n - 1))) % mod;
        long total = 0;
        for (int i = 0; i < n && i < 16; ++i)
            total = (10 * total + column) % mod;
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(2020));
    }
}
