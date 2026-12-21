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
        int size = 1;
        while ((long)size * size * size <= n) ++size;
        long[] cube = new long[size], sums = new long[size];
        cube[1] = 1;
        for (int i = 2; i < size; ++i) {
            cube[i] = (long)i*i*i;
            long length = cube[i] - cube[i-1];
            sums[i] = sums[i-1] + length + prefix(length, cube, sums, i-1);
        }
        return prefix(n, cube, sums, size-1);
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
