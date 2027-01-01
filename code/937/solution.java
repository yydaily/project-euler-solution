import java.util.BitSet;

class Solver {
    static long solve(int limit) {
        BitSet composite = new BitSet(limit/2+1), flip = new BitSet(limit+1);
        for (int p = 3; p <= limit; p += 2) {
            if (composite.get(p/2)) continue;
            boolean small = p <= limit/p;
            if (small) {
                for (int j = p*p; j <= limit; j += 2*p) composite.set(j/2);
            }
            if (p%8 < 5) continue;
            int exponent = 0, old = 0;
            int square = small ? p*p : 0, nextSquare = square;
            for (int j = p; j <= limit; j += p) {
                ++exponent;
                if (j == nextSquare) {
                    nextSquare += square;
                    ++exponent;
                    int q = j/square;
                    while (q%p == 0) {
                        q /= p;
                        ++exponent;
                    }
                }
                int next = (Integer.bitCount(exponent) & 1);
                if (old != next) flip.flip(j);
                old = next;
            }
        }

        // The ramified prime 2 contributes one binary shift, preserving parity.
        long factorial = 1, total = 0;
        int odd = 0, twos = 0;
        for (int n = 1; n <= limit; ++n) {
            factorial = factorial*n % 1000000007;
            if (flip.get(n)) odd ^= 1;
            twos += Integer.numberOfTrailingZeros(n);
            if (odd == (Integer.bitCount(twos) & 1)) total += factorial;
        }
        return total % 1000000007;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
