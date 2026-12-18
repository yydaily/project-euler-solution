import java.util.ArrayList;
import java.util.List;

class Solver {
    public static void main(String[] args) {
        final int limit = 64_000_000, block = 1 << 18;
        List<Integer> primes = new ArrayList<>();
        for (int p = 2; p * p < limit; p++) {
            boolean prime = true;
            for (int q : primes) {
                if (q * q > p) break;
                if (p % q == 0) {
                    prime = false;
                    break;
                }
            }
            if (prime) primes.add(p);
        }

        long total = 0;
        int[] remaining = new int[block];
        long[] sigma = new long[block];
        for (int low = 1; low < limit; low += block) {
            int size = Math.min(block, limit - low);
            for (int i = 0; i < size; i++) {
                remaining[i] = low + i;
                sigma[i] = 1;
            }
            for (int p : primes) {
                if (p * p >= low + size) break;
                for (int i = (p - low % p) % p; i < size; i += p) {
                    long factor = 1;
                    do {
                        remaining[i] /= p;
                        factor = factor * p * p + 1;
                    } while (remaining[i] % p == 0);
                    sigma[i] *= factor;
                }
            }
            for (int i = 0; i < size; i++) {
                // A remaining prime can only occur to the first power.
                long q = remaining[i];
                if (q > 1) sigma[i] *= 1 + q * q;
                long root = Math.round(Math.sqrt(sigma[i]));
                if (root * root == sigma[i]) total += low + i;
            }
        }
        System.out.println(total);
    }
}
