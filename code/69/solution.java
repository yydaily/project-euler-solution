class Solver {
    private static boolean isPrime(int n) {
        for (int d = 2; d * d <= n; d++)
            if (n % d == 0)
                return false;
        return true;
    }

    public static void main(String[] args) {
        final int limit = 1_000_000;
        int product = 1;
        // Each new prime p multiplies n/phi(n) by p/(p-1), largest for small p.
        for (int p = 2; p <= limit / product; p++)
            if (isPrime(p))
                product *= p;
        System.out.println(product);
    }
}
