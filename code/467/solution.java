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

        // LCS lengths use two rows. Keep only the chosen direction per cell.
        boolean[] takeA = new boolean[n*n];
        int[] below = new int[n+1];
        int[] row = new int[n+1];
        for (int i = n-1; i >= 0; i--) {
            for (int j = n-1; j >= 0; j--) {
                if (a[i] == b[j]) row[j] = below[j+1]+1;
                else {
                    boolean first = below[j] > row[j+1] ||
                        (below[j] == row[j+1] && a[i] < b[j]);
                    takeA[i*n+j] = first;
                    row[j] = first ? below[j] : row[j+1];
                }
            }
            int[] temp = below;
            below = row;
            row = temp;
        }

        long value = 0;
        int i = 0, j = 0;
        while (i < n || j < n) {
            int digit;
            if (i < n && j < n && a[i] == b[j]) {
                digit = a[i++];
                j++;
            } else if (j == n || (i < n && takeA[i*n+j])) digit = a[i++];
            else digit = b[j++];
            value = (10*value+digit)%1000000007;
        }
        return (int)value;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000));
    }
}
