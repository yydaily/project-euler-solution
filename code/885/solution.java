class Solver {
    static long solve(int n) {
        final long mod = 1123455689;
        long sum = 0, count = 1;
        for (int i = 0; i < n; ++i) count = count * 10 % (9*mod);
        for (int d = 1; d <= 9; ++d) {
            long weighted = 1;
            for (int i = 0; i < n; ++i) {
                weighted = weighted * (100 - 9*d) % (9*mod);
            }
            sum += (weighted + 9*mod - count) / 9;
        }
        return sum % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(18));
    }
}
