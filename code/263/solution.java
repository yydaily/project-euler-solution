class Solver {
    static final int LIMIT = 2000000000, STEP = 840;
    static int[] primes = new int[45000];
    static int size = 0;

    static boolean prime(int n) {
        for (int i = 0; i < size; ++i) {
            int p = primes[i];
            if (p > n / p) break;
            if (n % p == 0) return false;
        }
        return n > 1;
    }

    static boolean practical(int n) {
        long sigma = 1;
        for (int i = 0; i < size; ++i) {
            int p = primes[i];
            if (p > n / p) break;
            // Every remaining prime factor is at least p and at most n.
            if (n <= sigma + 1) return true;
            if (p > sigma + 1) return false;
            if (n % p != 0) continue;
            long factor = 1;
            while (n % p == 0) {
                n /= p;
                factor = factor * p + 1;
            }
            sigma *= factor;
        }
        return n <= sigma + 1;
    }

    static boolean[] sieve(int start) {
        boolean[] blocked = new boolean[(LIMIT - start) / STEP + 1];
        for (int i = 0; i < size; ++i) {
            int p = primes[i];
            if (p <= 7) continue;
            // Find the first index in each arithmetic progression divisible by p.
            int multiple = 1;
            while ((1 + multiple * p) % STEP != 0) ++multiple;
            int inverse = (1 + multiple * p) / STEP;
            for (int delta = -9; delta <= 9; delta += 6) {
                int first = (p - (start + delta) % p) * inverse % p;
                if (start + delta + first * STEP == p) first += p;
                for (int j = first; j < blocked.length; j += p) blocked[j] = true;
            }
        }
        return blocked;
    }

    static boolean valid(int n) {
        for (int j = -8; j <= 8; j += 4) {
            if (!practical(n + j)) return false;
        }
        for (int j = 1; j <= 7; j += 2) {
            if (j != 3 && (prime(n - j) || prime(n + j))) return false;
        }
        return true;
    }

    public static void main(String[] args) {
        for (int p = 2; p <= (LIMIT + 9) / p; ++p) {
            if (prime(p)) primes[size++] = p;
        }
        boolean[][] blocked = {sieve(20), sieve(820)};
        int found = 0;
        long sum = 0;
        for (int i = 0; i < blocked[0].length; ++i) {
            for (int j = 0; j < 2; ++j) {
                int n = STEP * i + 20 + 800 * j;
                if (n > LIMIT || blocked[j][i] || !valid(n)) continue;
                sum += n;
                if (++found == 4) {
                    System.out.println(sum);
                    return;
                }
            }
        }
    }
}
