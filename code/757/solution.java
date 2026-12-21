class Solver {
    static long solve(long limit) {
        int rows = 1;
        while ((long)rows*(rows+1)*rows*(rows+1) <= limit) ++rows;
        long[] start = new long[rows], values = new long[1024];
        long total = 0, edge = 0;
        while (edge * edge < limit) {
            edge += 100000;
            long high = Math.min(edge * edge, limit);
            int size = 0;
            for (int i = 1; ; ++i) {
                long a = (long)i * (i+1);
                if (a*a > high) break;
                if (start[i] == 0) start[i] = i;
                long j = start[i];
                while (a*j*(j+1) <= high) {
                    if (size == values.length) values = java.util.Arrays.copyOf(values, 2*size);
                    values[size++] = a*j*(j+1);
                    ++j;
                }
                start[i] = j;
            }
            java.util.Arrays.sort(values, 0, size);
            for (int k = 0; k < size; ++k)
                if (k == 0 || values[k] != values[k-1]) ++total;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000000000L));
    }
}
