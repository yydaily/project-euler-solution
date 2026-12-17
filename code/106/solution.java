class Solver {
    static long choose(int n, int k) {
        long result = 1;
        for (int i = 1; i <= k; i++)
            result = result * (n - i + 1) / i;
        return result;
    }

    public static void main(String[] args) {
        final int n = 12;
        long total = 0;
        for (int k = 2; 2 * k <= n; k++) {
            long splits = choose(2 * k, k);
            // Remove the Catalan number of pairs ordered componentwise.
            total += choose(n, 2 * k) * (splits / 2 - splits / (k + 1));
        }
        System.out.println(total);
    }
}
