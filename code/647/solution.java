class Solver {
    public static void main(String[] args) {
        final long limit = 1000000000000L;
        long total = 0;
        for (long d = 1; ; d += 2) {
            long c = d-2;
            // B = c^2 * (A-1) / (8*d), so both bounds constrain the same square.
            long bound = Math.min(limit, 1+8*d*limit/(c*c));
            long m = ((long)Math.sqrt(bound)-1)/(2*d);
            if (m == 0) break;
            long sum = m*(m+1)/2;
            long squares = m*(m+1)*(2*m+1)/6;
            total += m + (d+2)*(d+2)*((d*squares+sum)/2);
        }
        System.out.println(total);
    }
}
