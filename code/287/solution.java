class Solver {
    static long length(int n) {
        final long radius = 1L << (n - 1);
        final long square = radius * radius;
        long splits = 1;
        for (long side = 2; side <= radius; side *= 2) {
            long blocks = radius / side;
            for (long start = 0; start < radius; start += side) {
                for (long x = start; x <= start + 1; ++x) {
                    long last = x + side - 1;
                    long near = (long) Math.sqrt(square - x * x);
                    long far = (long) Math.sqrt(square - last * last);
                    // Rows containing black pixels minus completely black rows.
                    splits += Math.min(blocks, near / side + 1) + (near + side - 1) / side;
                    splits -= far / side + (far + 1) / side;
                }
            }
        }
        return 7 * splits + 2;
    }

    public static void main(String[] args) {
        System.out.println(length(24));
    }
}
