class Solver {
    public static void main(String[] args) {
        // ways[length] counts strings over the digits processed so far.
        long[] ways = new long[19];
        ways[0] = 1;
        for (int digit = 0; digit < 10; ++digit) {
            long[] next = new long[19];
            for (int length = 0; length <= 18; ++length) {
                int choose = 1;
                for (int copies = 0; copies <= 3 && copies <= length; ++copies) {
                    next[length] += choose * ways[length - copies];
                    choose = choose * (length - copies) / (copies + 1);
                }
            }
            ways = next;
        }
        // By symmetry one tenth of the strings start with zero.
        System.out.println(ways[18] / 10 * 9);
    }
}
