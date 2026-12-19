#include <iostream>
#include <vector>
#include <cmath>
#include <stdexcept>

int solve(int n) {
    double pi = std::acos(-1.0);
    double h = std::log((1+std::sqrt(5.0))/2);
    // Logarithm of the integral, with the leading Stirling approximation.
    double value = (n+0.5)*std::log(n)-n+0.5*std::log(2*pi)-(n+1)*std::log(h);
    double error = 2*h/std::sqrt(2*pi*n);
    // The lower bound also pays for rounding each column down.
    double low = 4+(value+std::log(1-2*error))/h;
    double high = 4+(value+1.0/(12*n)+std::log(1+error))/h;
    if ((int)low != (int)high) throw std::logic_error("bounds do not agree");
    return (int)low;
}

int main() {
    std::cout << solve(1234567) << '\n';
}
