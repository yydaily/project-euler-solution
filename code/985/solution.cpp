#include <iostream>
#include <cmath>
int solve(int steps) {
    const double pi = std::acos(-1.0);
    double tolerance = pi/(6*(1 << (steps-1)));
    int a = (int)(1/(2*std::cos(pi/3-tolerance)-1)) + 1;
    double delta = pi/3 - std::acos((a+1.0)/(2*a));
    if (delta >= tolerance || 4*delta < tolerance) return -1;
    return 3*a+1;
}

int main() {
    std::cout << solve(20) << '\n';
}
