class Solver {
    static long solve(int limit) {
        byte[] composite = new byte[limit/2+1], flip = new byte[limit+1];
        for (int p = 3; p <= limit; p += 2) {
            if (composite[p/2] != 0) continue;
            boolean small = p <= limit/p;
            if (small) {
                for (int j = p*p; j <= limit; j += 2*p) composite[j/2] = 1;
            }
            if (p%8 < 5) continue;
            int exponent = 0, old = 0;
            for (int j = p; j <= limit; j += p) {
                ++exponent;
                if (small) {
                    int q = j/p;
                    while (q%p == 0) {
                        q /= p;
                        ++exponent;
                    }
                }
                int next = (Integer.bitCount(exponent) & 1);
                flip[j] ^= old ^ next;
                old = next;
            }
        }

        // The ramified prime 2 contributes one binary shift, preserving parity.
        long factorial = 1, total = 0;
        int odd = 0, twos = 0;
        for (int n = 1; n <= limit; ++n) {
            factorial = factorial*n % 1000000007;
            odd ^= flip[n];
            twos += Integer.numberOfTrailingZeros(n);
            if (odd == (Integer.bitCount(twos) & 1)) total += factorial;
        }
        return total % 1000000007;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
