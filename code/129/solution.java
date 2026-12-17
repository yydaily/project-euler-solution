import java.util.ArrayList;
import java.util.List;

class Solver {
    static List<Integer> primeFactors(int n) {
        List<Integer> factors = new ArrayList<>();
        for (int p = 2; p * p <= n; p++) {
            if (n % p == 0) {
                factors.add(p);
                while (n % p == 0)
                    n /= p;
            }
        }
        if (n > 1)
            factors.add(n);
        return factors;
    }

    static long powerOfTen(int exponent, int modulus) {
        long result = 1, base = 10;
        while (exponent > 0) {
            if (exponent % 2 != 0)
                result = result * base % modulus;
            base = base * base % modulus;
            exponent /= 2;
        }
        return result;
    }

    static int repunitLength(int n) {
        // The order of 10 modulo 9n divides phi(9n).
        int modulus = 9 * n;
        int order = modulus;
        for (int p : primeFactors(modulus))
            order -= order / p;
        for (int p : primeFactors(order))
            while (order % p == 0 && powerOfTen(order / p, modulus) == 1)
                order /= p;
        return order;
    }

    public static void main(String[] args) {
        final int threshold = 1_000_000;
        for (int n = threshold + 1; ; n += 2) {
            if (n % 5 != 0 && repunitLength(n) > threshold) {
                System.out.println(n);
                break;
            }
        }
    }
}
