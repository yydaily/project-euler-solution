#include <iostream>
#include <cmath>
#include <iomanip>
#include <sstream>
double area(int p, int q) {
    double t = std::acos(-1.0)/p;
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
