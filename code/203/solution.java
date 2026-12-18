import java.util.HashSet;
import java.util.Set;

class Solver {
    // All prime factors of C(n, k) divide n!, with n <= 50.
    static final int[] PRIMES = {2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47};

    static boolean squarefree(long value) {
        for (int p : PRIMES) {
            if (value % (p * p) == 0) return false;
        }
        return true;
    }

    public static void main(String[] args) {
        Set<Long> values = new HashSet<>();
        values.add(1L);
        for (int n = 0; n <= 50; n++) {
            long value = 1;
            for (int k = 1; k <= n / 2; k++) {
                value = value * (n - k + 1) / k;
                values.add(value);
            }
        }
        long sum = 0;
        for (long v : values) {
            if (squarefree(v)) sum += v;
        }
        System.out.println(sum);
    }
}
