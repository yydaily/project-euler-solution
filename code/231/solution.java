class Solver {
    static long contribution(int n, int k, int p) {
        long sum = 0;
        for (long power = p; power <= n; power *= p) {
            sum += p * (n / power - k / power - (n - k) / power);
        }
        return sum;
    }

    static long factorSum(int n, int k) {
        // Index i represents the odd number 2*i + 1.
        boolean[] composite = new boolean[(n + 1) / 2];
        for (int p = 3; p * p <= n; p += 2) {
            if (composite[p / 2]) continue;
            for (int j = p * p; j <= n; j += 2 * p) composite[j / 2] = true;
        }
        long total = contribution(n, k, 2);
        for (int p = 3; p <= n; p += 2) {
            if (!composite[p / 2]) total += contribution(n, k, p);
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(factorSum(20_000_000, 15_000_000));
    }
}
