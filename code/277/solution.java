class Solver {
    public static void main(String[] args) {
        String prefix = "UDDDUdddDDUDDddDdDddDDUDDdUUDd";
        long start = 0, step = 1, value = 0, stride = 1;
        for (char op : prefix.toCharArray()) {
            int residue = op == 'D' ? 0 : op == 'U' ? 1 : 2;
            int scale = op == 'D' ? 1 : op == 'U' ? 4 : 2;
            int offset = op == 'D' ? 0 : op == 'U' ? 2 : -1;
            // The inverse of a nonzero residue modulo 3 is itself.
            long t = (residue + 3 - value % 3) * (stride % 3) % 3;
            start += t * step;
            step *= 3;
            value = (scale * (value + t * stride) + offset) / 3;
            stride *= scale;
        }
        long limit = 1000000000000000L;
        if (start <= limit) start += ((limit - start) / step + 1) * step;
        System.out.println(start);
    }
}
