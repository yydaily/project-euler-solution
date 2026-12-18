class Solver {
    static long choose(int n, int k) {
        if (k < 0 || k > n) return 0;
        long value = 1;
        for (int i = 1; i <= k; i++) value = value * (n - i + 1) / i;
        return value;
    }

    public static void main(String[] args) {
        int n = 70 / 5;  // Crossings of each edge between headings.
        long total = 0;
        for (int j = 0; j <= n; j++) {
            // Orders of exits with the last turn fixed at a non-start heading.
            long left = choose(n - 1, j - 1);
            long right = choose(n - 1, j);
            // Each cut of the five-cycle gives one possible last-exit tree.
            for (int k = 0; k <= 4; k++) {
                long ways = choose(n, j);
                for (int i = 0; i < 4; i++) ways *= i < k ? left : right;
                total += ways;
            }
        }
        System.out.println(total);
    }
}
