class Solver {
    static int solve(int steps) {
        final double pi = Math.acos(-1.0);
        double tolerance = pi/(6*(1 << (steps-1)));
        int a = (int)(1/(2*Math.cos(pi/3-tolerance)-1)) + 1;
        double delta = pi/3 - Math.acos((a+1.0)/(2*a));
        if (delta >= tolerance || 4*delta < tolerance) return -1;
        return 3*a+1;
    }

    public static void main(String[] args) {
        System.out.println(solve(20));
    }
}
