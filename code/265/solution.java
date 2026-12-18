class Solver {
    static long visit(long word, long seen, int remaining) {
        // The last four bits must match the initial zero prefix.
        if (remaining == 0) return (word & 15) == 0 ? word >> 4 : 0;
        long total = 0;
        for (int bit = 0; bit <= 1; ++bit) {
            long child = (word << 1) | bit;
            long flag = 1L << (child & 31);
            if ((seen & flag) == 0) total += visit(child, seen | flag, remaining - 1);
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(visit(0, 1, 31));
    }
}
