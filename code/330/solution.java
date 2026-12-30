class Solver {
    static long power(long a, int n, int p) {
        long value = 1;
        while (n > 0) {
            if (n % 2 == 1) value = value * a % p;
            a = a * a % p;
            n /= 2;
        }
        return value;
    }

    static long residue(int n, int p) {
        long factorial = 1;
        for (int i = 1; i <= n && i <= p; ++i) factorial = factorial * i % p;
        // Evaluate both polynomial sums by Horner's rule.
        int r = n % p;
        long result = 0;
        for (int k = 0; k < p; ++k) {
            long falling = 1, value = 1;
            for (int i = 0; i < r; ++i) {
                falling = falling * (n - i) % p;
                value = (value * k + falling) % p;
            }
            result = (2 * result + value * power(k, n - r, p)) % p;
        }
        return (factorial - result + p) % p;
    }

    static long solve(int n) {
        long result = 0, modulus = 1;
        for (int p : new int[]{7, 11, 73, 101, 137}) {
            long delta = (residue(n, p) - result % p + p) * power(modulus % p, p - 2, p) % p;
            result += delta * modulus;
            modulus *= p;
        }
        return result;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000));
    }
}
