import { Component } from '@angular/core';
import { NewServiceWindow } from '../../components/new-service-window/new-service-window';
import { Location } from '@angular/common';
import { ApiService } from '../../core/services/api.service';
import { OnInit } from '@angular/core';
import { response } from 'express';
import { consumerPollProducersForChange } from '@angular/core/primitives/signals';
import { ServiceReturn } from '../../core/interfaces/services-returns';

@Component({
  selector: 'app-monitors',
  imports: [
    NewServiceWindow
  ],
  templateUrl: './monitors.html',
  styleUrl: './monitors.scss',
})
export class Monitors implements OnInit {
  services: ServiceReturn[] = [];
  serviceName: string[] = [];
  serviceDns: string[] = [];

  newServiceWindowIsVisible = false;

  constructor(
    private apiService: ApiService
  ){}

  ngOnInit(): void {
    this.apiService.GetAllRegisteredServices().subscribe({
      next: (response) => {
        this.services = response

        // for(let i=0; i < response.length; i++) {
        //   this.serviceName.push(response[i].name)
        //   this.serviceDns.push(response[i].dns)
        // }
      },
      error: (err) => {
        console.error("Error while trying to get services from the database.", err)
      }
    })
  }

  openNewServiceWindow(): void {
    this.newServiceWindowIsVisible = true;
  }

  
}
