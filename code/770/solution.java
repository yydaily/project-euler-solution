class Solver {
    static long threshold(long a, long b) {
        // a/b = X/(2-X). Enclose pi between consecutive billionths.
        long scaled = a*a*1000000000;
        long low = b*b*3141592653L;
        long high = b*b*3141592654L;
        long n = (4*scaled + 3*low - 1) / (4*low);
        if ((3*n-2)*high >= 3*scaled)
            throw new IllegalArgumentException("Bounds do not certify the previous integer");
        return n;
    }

    public static void main(String[] args) {
        System.out.println(threshold(19999, 1));
    }
}
