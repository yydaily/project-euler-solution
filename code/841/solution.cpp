#include <iostream>
#include <cmath>
#include <iomanip>
#include <sstream>
double endpoint(double y, double h) {
    // y = tan(x)^2, h = (pi/p)^2.
    double third = 2+y*(8+6*y);
    double fifth = 16+y*(136+y*(240+120*y));
    return 1+y-h*(third/12-h*fifth/120);
}

double area(int p, int q) {
    double t = std::acos(-1.0)/p;
    if (p >= 100000 && 5L*q <= 2L*p) {
        double z = std::tan(q*t);
        double start = endpoint(0, t*t);
        return (p*t/2)*(endpoint(z*z, t*t) + (q%2 == 1 ? start : -start));
    }
    double scale = 2*std::sin(t)*std::sin(t);
    double sum = q%2 ? std::tan(t) : 0, error = 0;
    for (int k = q; k >= 2; k -= 2) {
        double term = scale*std::tan((k-1)*t)/(std::cos(k*t)*std::cos((k-2)*t));
        double y = term-error, next = sum+y;
        error = (next-sum)-y;
        sum = next;
    }
    return p*sum;
}

std::string solve() {
    double total = 0;
    int a = 1, b = 2;
    for (int n = 3; n <= 34; ++n) {
        total += area(a+b, a);
        int next = a+b;
        a = b;
        b = next;
    }
    std::ostringstream out;
    out << std::fixed << std::setprecision(10) << total;
    return out.str();
}

int main() {
    std::cout << solve() << '\n';
}
