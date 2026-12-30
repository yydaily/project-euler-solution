class Solver {
    static long solve(long limit) {
        final int width = 2048;
        int rows = 1, slots = 0;
        while ((long)rows*(rows+1)*rows*(rows+1) <= limit) {
            slots += width/rows + 1;
            ++rows;
        }
        long[] start = new long[rows];
        for (int i = 1; i < rows; ++i) start[i] = i;
        int size = 1;
        while (size < 2*slots) size *= 2;
        long[] table = new long[size];
        long total = 0;
        for (long edge = 0; edge*edge < limit; edge += width) {
            long low = edge*edge;
            long high = Math.min((edge+width)*(edge+width), limit);
            for (int i = 1; i < rows; ++i) {
                long a = (long)i*(i+1);
                if (a*a > high) break;
                long j = start[i];
                while (a*j*(j+1) <= high) {
                    long value = a*j*(j+1);
                    int k = (int)((value >> 2) ^ (value >> 19)) & (size-1);
                    // Entries from earlier intervals are empty in this interval.
                    while (table[k] > low && table[k] != value) k = (k+1) & (size-1);
                    if (table[k] <= low) {
                        table[k] = value;
                        ++total;
                    }
                    ++j;
                }
                start[i] = j;
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000000000L));
    }
}
