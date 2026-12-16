import java.util.ArrayList;
import java.util.List;

class Solver {
    // All candidates are odd and at least 3.
    static boolean isOddPrime(long n, List<Integer> primes) {
        for (int p : primes) {
            if ((long) p * p > n) {
                break;
            }
            if (n % p == 0) {
                return false;
            }
        }
        return true;
    }

    public static void main(String[] args) {
        List<Integer> primes = new ArrayList<>();
        int primeCount = 0;
        for (int side = 3; ; side += 2) {
            // Each non-square corner is below side^2, so earlier odd primes suffice.
            long square = (long) side * side;
            for (int k = 1; k <= 3; k++) {
                if (isOddPrime(square - k * (side - 1), primes)) {
                    primeCount++;
                }
            }
            if (10 * primeCount < 2 * side - 1) {
                System.out.println(side);
                return;
            }

            // Extend the divisor list for the next layer.
            if (isOddPrime(side, primes)) {
                primes.add(side);
            }
        }
    }
}
