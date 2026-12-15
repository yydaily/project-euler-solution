class Solver {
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

    private static int largestPrime(int prefix, String digits) {
        if (digits.isEmpty()) {
            return isPrime(prefix) ? prefix : 0;
        }

        // Removing one digit preserves descending order for the remaining choices.
        for (int i = 0; i < digits.length(); i++) {
            int next = prefix * 10 + (digits.charAt(i) - '0');
            String remaining = digits.substring(0, i) + digits.substring(i + 1);
            int prime = largestPrime(next, remaining);
            if (prime != 0) {
                return prime;
            }
        }
        return 0;
    }

    public static void main(String[] args) {
        // For 2 <= k <= 9, only k = 7 and 4 have digit sums not divisible by 3.
        for (String digits : new String[] {"7654321", "4321"}) {
            int prime = largestPrime(0, digits);
            if (prime != 0) {
                System.out.println(prime);
                return;
            }
        }
    }
}
