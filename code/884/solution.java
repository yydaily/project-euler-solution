import java.util.Arrays;

class Solver {
    static long prefix(long n, long[] cube, long[] sums, int last) {
        long total = 0;
        while (n > 1) {
            int i = Arrays.binarySearch(cube, 1, last+1, n);
            if (i < 0) i = -i - 2;
            n -= cube[i];
            total += sums[i] + n;
            last = i;
        }
        return total;
    }

    static long solve() {
        long n = 100000000000000000L;
        long root = 0;
        while ((root+1)*(root+1)*(root+1) <= n) ++root;
        long maxGap = 3*root*(root+1)+1, total = 0;
        int size = 1;
        while ((long)size*size*size <= maxGap) ++size;
        long[] cube = new long[size], sums = new long[size];
        int last = 0;
        for (long k = 1; k <= root; ++k) {
            long value = k*k*k;
            // Prefix queries use only block lengths, never the full upper bound.
            if (value <= maxGap) {
                cube[++last] = value;
                sums[last] = total;
            }
            long length = Math.min(n-value, 3*k*(k+1)+1);
            total += length + prefix(length, cube, sums, last);
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
