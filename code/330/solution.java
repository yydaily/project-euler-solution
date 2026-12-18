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
        long result = 1;
        for (int i = 1; i <= n && i <= p; ++i) result = result * i % p;
        for (int k = 0; k < p; ++k) {
            // All falling factorials after i = n mod p vanish.
            long falling = 1, value = 0;
            for (int i = 0; i <= n % p; ++i) {
                value += falling * power(k, n - i, p);
                falling = falling * (n - i) % p;
            }
            result -= power(2, p - 1 - k, p) * value;
        }
        return (result % p + p) % p;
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
