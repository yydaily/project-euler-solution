import java.math.BigInteger;

class Solver {
    static int solve(int n) {
        int[] a = new int[n];
        int[] b = new int[n];
        for (int limit = 16; ; limit *= 2) {
            boolean[] composite = new boolean[limit+1];
            int p = 0, c = 0;
            for (int i = 2; i <= limit; i++) {
                int digit = (i-1)%9+1;
                if (!composite[i]) {
                    if (p < n) a[p++] = digit;
                    for (int k = i+i; k <= limit; k += i) composite[k] = true;
                } else if (c < n) b[c++] = digit;
            }
            if (p == n && c == n) break;
        }

        // Bit k represents column n-1-k. Store the horizontal differences of LCS.
        BigInteger[] same = new BigInteger[10], greater = new BigInteger[10];
        for (int d = 1; d <= 9; d++) same[d] = BigInteger.ZERO;
        for (int k = 0; k < n; k++) {
            int d = b[n-1-k];
            same[d] = same[d].setBit(k);
        }
        greater[9] = BigInteger.ZERO;
        for (int d = 8; d >= 1; d--) greater[d] = greater[d+1].or(same[d+1]);

        BigInteger row = BigInteger.ZERO;
        BigInteger[] takeA = new BigInteger[n];
        for (int i = n-1; i >= 0; i--) {
            BigInteger match = same[a[i]];
            BigInteger diff = row.subtract(match.andNot(row));
            row = row.or(match).and(diff);
            takeA[i] = row.or(greater[a[i]].andNot(diff));
        }

        long value = 0;
        int i = 0, j = 0;
        while (i < n || j < n) {
            int digit;
            if (i < n && j < n && a[i] == b[j]) {
                digit = a[i++];
                j++;
            } else if (j == n || (i < n && takeA[i].testBit(n-1-j))) digit = a[i++];
            else digit = b[j++];
            value = (10*value+digit)%1000000007;
        }
        return (int)value;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000));
    }
}
