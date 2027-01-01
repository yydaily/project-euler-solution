class Solver {
    static long solve(int width, int height) {
        int[][] grundy = new int[width+1][];
        grundy[1] = new int[2];
        long total = 0;
        int stable = 1;
        for (int w = 2; w <= width; ++w) {
            int bound = Math.min(height, 2*stable);
            int[][] pairs = new int[w/2+1][bound+1];
            int[] start = new int[w/2+1];
            for (int i = 1; i <= w/2; ++i) {
                int[] a = grundy[i];
                int[] b = grundy[w-i];
                for (int j = 1; j <= bound; ++j)
                    pairs[i][j] = a[Math.min(j, a.length-1)] ^ b[Math.min(j, b.length-1)];
                int t = bound;
                while (t > 1 && pairs[i][t] == pairs[i][t-1]) --t;
                start[i] = t;
            }

            int[] g = new int[bound+1], seen = new int[w*bound+1];
            long wins = 0, fixedWins = 0;
            for (int h = 2; h <= bound; ++h) {
                wins = 0;
                for (int i = 1; i <= w/2; ++i) {
                    int[] row = pairs[i];
                    int mult = (2*i == w) ? 1 : 2;
                    int t = start[i];
                    if (h >= 2*t) {
                        seen[0] = bound;
                        fixedWins += mult;
                        continue;
                    }
                    int first = Math.max(1, h-t+1);
                    if (h > t) {
                        int x = row[h-t] ^ row[t];
                        if (x < seen.length) seen[x] = bound;
                        if (x == 0) fixedWins += 2*mult;
                    }
                    for (int j = first; j <= h/2; ++j) {
                        int x = row[j] ^ row[h-j];
                        if (x < seen.length) seen[x] = Math.max(seen[x], h);
                        if (x == 0) wins += mult * (2*j == h ? 1 : 2);
                    }
                }
                wins += fixedWins;
                while (seen[g[h]] >= h) ++g[h];
                total += wins;
            }
            long rest = height - bound;
            total += rest*wins + (w-1)*rest*(rest+1)/2;
            while (bound > 1 && g[bound] == g[bound-1]) --bound;
            stable = Math.max(stable, bound);
            grundy[w] = java.util.Arrays.copyOf(g, bound+1);
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(123, 1234567));
    }
}
