class Solver {
    private static final int[] DIGITS = {1, 3, 7, 9};

    private static boolean isPrime(int n) {
        if (n < 2 || n % 2 == 0) {
            return n == 2;
        }
        for (int d = 3; d * d <= n; d += 2) {
            if (n % d == 0) {
                return false;
            }
        }
        return true;
    }

    private static boolean isLeftTruncatable(int n) {
        for (int power = 10; power < n; power *= 10) {
            if (!isPrime(n % power)) {
                return false;
            }
        }
        return true;
    }

    private static int sumExtensions(int prefix) {
        int total = 0;
        // Every prefix is prime, so removing digits from the right always works.
        for (int digit : DIGITS) {
            int n = prefix * 10 + digit;
            if (!isPrime(n)) {
                continue;
            }
            if (isLeftTruncatable(n)) {
                total += n;
            }
            // A failed left truncation can still lead to a solution, e.g. 31 -> 313.
            total += sumExtensions(n);
        }
        return total;
    }

    public static void main(String[] args) {
        int total = 0;
        for (int prime : new int[] {2, 3, 5, 7}) {
            total += sumExtensions(prime);
        }
        System.out.println(total);
    }
}
