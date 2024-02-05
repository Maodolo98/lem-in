# LEM-IN

## DESCRIPTION

Lem-in is a program written in Go that simulates an ant farm and aims to find the quickest way for ants to traverse the colony from the starting room to the ending room. The project involves reading a file that describes the ant farm's layout, processing the input data, and displaying the movements of ants as they navigate through rooms and tunnels.

## Project Overview

The ant farm is represented by rooms and tunnels. Each room is defined by a unique name and coordinates. Tunnels connect rooms, forming the colony structure. The ultimate goal is to efficiently move a specified number of ants from the starting room (##start) to the ending room (##end).

The program adheres to the following principles:

The shortest path is not necessarily the simplest.
The ant farm may have various configurations, such as multiple rooms, numerous links, or self-linked rooms.
The input file must be carefully formatted, and the program should handle errors gracefully.

The program displays the results in a specific format on the standard output:

```console
number_of_ants
the_rooms
the_links

Lx-y Lz-w Lr-o ...
```

## Getting Started

These instructions will help you run the lem-in program on your machine.

Prerequisites
Make sure you have Go installed on your machine. If not, you can download and install it from the official Go website.

Running the Program
Clone the repository to your local machine:

```bash
git clone https://learn.zone01dakar.sn/git/maolo/lem-in.git
cd lem-in
```

Run the lem-in program with a test file:

## Authors

- [@malcoulibaly](https://learn.zone01dakar.sn/git/malcoulibaly)
- [@maolo](https://learn.zone01dakar.sn/git/maolo)
- [@sedia](https://learn.zone01dakar.sn/git/sedia)
- [@kallgueye](https://learn.zone01dakar.sn/git/kallgueye)
 
