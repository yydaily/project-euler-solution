class Solver {
    static class Axis {
        int total, limit;
        long[] freq;

        Axis(int n, boolean triangular) {
            int[] lengths = new int[(int)Math.sqrt(2*n)+1];
            int count = 0;
            for (int k = 1; ; k++) {
                int w = triangular ? k*(k+1)/2 : k*k;
                if (w > n) break;
                lengths[count++] = w;
            }
            // A mex is at most count, so every prefix XOR also fits in size.
            int size = 1;
            while (size <= count) size *= 2;
            int[] prefix = new int[n+1], seen = new int[size];
            freq = new long[size];
            int active = 0;
            for (int i = 1; i <= n; i++) {
                if (active < count && lengths[active] == i) ++active;
                int prev = prefix[i-1];
                for (int j = 0; j < active; j++)
                    seen[prev ^ prefix[i-lengths[j]]] = i;
                int mex = 0;
                while (seen[mex] == i) mex++;
                prefix[i] = prev ^ mex;
            }
            for (int j = 0; j < count; j++)
                for (int i = lengths[j]; i <= n; i++)
                    freq[prefix[i] ^ prefix[i-lengths[j]]]++;
            total = prefix[n];
            limit = size;
            while (limit > total+1 && freq[limit-1] == 0) limit--;
        }
    }

    static int[][] products(int rows, int cols) {
        int[][] p = new int[rows][cols];
        for (int i = 1; i < rows; i++) {
            for (int j = 1; j < cols; j++) {
                if ((i & (i-1)) != 0) {
                    p[i][j] = p[i & -i][j] ^ p[i & (i-1)][j];
                } else if ((j & (j-1)) != 0) {
                    p[i][j] = p[i][j & -j] ^ p[i][j & (j-1)];
                } else {
                    // Only pairs of basis bits require a mex.
                    boolean[] seen = new boolean[i*j+1];
                    for (int a = 0; a < i; a++)
                        for (int b = 0; b < j; b++) {
                            int v = p[a][j] ^ p[i][b] ^ p[a][b];
                            if (v <= i*j) seen[v] = true;
                        }
                    while (seen[p[i][j]]) p[i][j]++;
                }
            }
        }
        return p;
    }

    static long solve(int n) {
        Axis x = new Axis(n, false), y = new Axis(n, true);
        int[][] p = products(x.limit, y.limit);
        int target = p[x.total][y.total];
        long answer = 0;
        for (int i = 1; i < x.limit; i++)
            for (int j = 1; j < y.limit; j++)
                if (p[i][j] == target) answer += x.freq[i]*y.freq[j];
        return answer;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
