import java.util.stream.IntStream;

class Solver {
    static long first(int row) {
        return (long) row * (row - 1) / 2 + 1;
    }

    static int[] sieve(int limit) {
        boolean[] composite = new boolean[limit + 1];
        for (int p = 2; p * p <= limit; ++p) {
            if (composite[p]) continue;
            for (int i = p * p; i <= limit; i += p) composite[i] = true;
        }
        return IntStream.rangeClosed(2, limit).filter(p -> !composite[p]).toArray();
    }

    static boolean isCentre(int row, int col, boolean[] composite, long low) {
        if (composite[(int) (first(row) + col - low)]) return false;
        int count = 0;
        for (int r = row - 1; r <= row + 1; ++r) {
            int offset = (int) (first(r) - low);
            for (int c = Math.max(0, col - 1); c <= Math.min(r - 1, col + 1); ++c) {
                if (!composite[offset + c]) ++count;
            }
        }
        return count >= 3;  // The centre itself and two prime neighbours.
    }

    static long rowSum(int n, int[] primes) {
        // A triplet touching row n can span at most rows n-2 through n+2.
        long low = first(Math.max(1, n - 2)), high = first(n + 3);
        boolean[] composite = new boolean[(int) (high - low)];
        if (low == 1) composite[0] = true;
        for (long p : primes) {
            if (p * p >= high) break;
            long start = Math.max(p * p, (low + p - 1) / p * p);
            for (long v = start; v < high; v += p) composite[(int) (v - low)] = true;
        }

        long total = 0;
        for (int col = 0; col < n; ++col) {
            long value = first(n) + col;
            if (composite[(int) (value - low)]) continue;
            boolean member = false;
            for (int r = n - 1; r <= n + 1 && !member; ++r) {
                for (int c = Math.max(0, col - 1); c <= Math.min(r - 1, col + 1); ++c) {
                    if (isCentre(r, c, composite, low)) {
                        member = true;
                        break;
                    }
                }
            }
            if (member) total += value;
        }
        return total;
    }

    public static void main(String[] args) {
        int[] primes = sieve((int) Math.sqrt(first(7208785 + 3) - 1));
        System.out.println(rowSum(5678027, primes) + rowSum(7208785, primes));
    }
}
